#!/usr/bin/env python3
# /// script
# requires-python = ">=3.11"
# dependencies = ["pyyaml"]
# ///
"""Generate tui-builder's OKF v0.3 bundle in kb/ from the repo.

    uv run scripts/kb/generate.py               # rewrite kb/
    uv run scripts/kb/generate.py --check       # exit 1 if kb/ is stale
    uv run scripts/kb/generate.py --ref v0.11.0 # pin source links to a tag

Two kinds of concept come out of it:

  * extracted: glossary terms, rules, anti-patterns, limitations, Go packages,
    example configs and documentation pages, lifted mechanically from the repo.
    generated.by is this script.
  * authored: concepts.yaml, hand-written framing prose plus verbatim excerpts.
    generated.by is the agent that wrote the prose.

Source links are pinned to a tag (x-tui-builder-version on kb/index.md), not a
commit: a committed bundle can't name the commit that contains it. Before
pushing a release tag, re-pin with --ref <tag> and commit the result, so the
tagged tree's bundle links to itself.

tuilib has its own bundle, shipped in its Go module. Concepts link into it with
`tuilib-kb:<path>`, which becomes a GitHub link at the tuilib version go.mod
requires. The target is checked against the module's kb/ on disk, so a tuilib
bump that renames a concept fails here rather than leaving a dead link. A
bundle-relative path would not do: tuilib's bundle is outside this one, and
OKF consumers must not read outside the bundle root.

generated.at is kept when a concept's content is unchanged apart from the
pinned ref, because OKF says `at` is the last meaningful change; a re-pin
must not drop human reviews out of date. verified events are carried over.
"""

from __future__ import annotations

import argparse
import posixpath
import re
import subprocess
import sys
from dataclasses import dataclass, field
from datetime import datetime, timezone
from pathlib import Path

import yaml

HERE = Path(__file__).resolve().parent
ROOT = HERE.parent.parent
BUNDLE = ROOT / "kb"
GH = "https://github.com/jsdrews/tui-builder"
MODULE = "github.com/jsdrews/tui-builder"
TUILIB = "github.com/jsdrews/tuilib"
TUILIB_GH = "https://github.com/jsdrews/tuilib"
NOW = datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")
GEN_ACTOR = "okfgen/0.2"
REF_KEY = "x-tui-builder-version"
REF = ""  # set in main
TUILIB_VERSION = ""  # set in main
TUILIB_KB: Path | None = None  # tuilib's bundle in the module cache

SPEC = yaml.safe_load((HERE / "concepts.yaml").read_text())


def sh(args, ok_fail=False):
    r = subprocess.run(args, cwd=ROOT, capture_output=True, text=True)
    if r.returncode and not ok_fail:
        raise SystemExit(f"{' '.join(args)} failed:\n{r.stderr}")
    return r.stdout


def gh_url(rel, kind="blob", anchor=""):
    return f"{GH}/{kind}/{REF}/{rel}{anchor}"


def slugify(s, words=None):
    s = re.sub(r"`|\*", "", s).lower()
    s = re.sub(r"[^a-z0-9]+", "-", s).strip("-")
    if words:
        s = "-".join(s.split("-")[:words])
    return s or "x"


def plain(s):
    """Markdown → plain one-liner, for descriptions."""
    s = re.sub(r"\[([^\]]*)\]\([^)]*\)", r"\1", s)
    s = re.sub(r"[*_]{1,2}([^*_]+)[*_]{1,2}", r"\1", s)
    return " ".join(s.split())


def first_sentence(s, limit=300):
    s = plain(s)
    m = re.match(r"(.+?[.!?])(\s|$)", s)
    out = m.group(1) if m else s
    return out if len(out) <= limit else out[: limit - 1].rstrip() + "…"


def read(rel):
    return (ROOT / rel).read_text()


# ---------------------------------------------------------------- tuilib's bundle

TUILIB_LINK = re.compile(r"tuilib-kb:([^)\s#]+)(#[^)\s]*)?")


def tuilib_kb_url(path, anchor=""):
    if not (TUILIB_KB / path).exists():
        raise SystemExit(f"tuilib-kb:{path} is not in tuilib {TUILIB_VERSION}'s bundle ({TUILIB_KB})")
    return f"{TUILIB_GH}/blob/{TUILIB_VERSION}/kb/{path}{anchor or ''}"


def resolve_tuilib_links(text):
    return TUILIB_LINK.sub(lambda m: tuilib_kb_url(m.group(1), m.group(2)), text)


def tuilib_pkg(rel):
    """tuilib's package page for pkg/x, or None when its bundle has none."""
    path = f"packages/{rel.replace('/', '-')}.md"
    return path if (TUILIB_KB / path).exists() else None


# ---------------------------------------------------------------- concepts


@dataclass
class Concept:
    path: str  # bundle-relative, e.g. "packages/internal-screen.md"
    fm: dict
    body: str
    actor: str = GEN_ACTOR
    sources: list = field(default_factory=list)
    extra: dict = field(default_factory=dict)  # x- keys


CONCEPTS: dict[str, Concept] = {}
FILEMAP: dict[str, str] = {}  # repo-rel file or dir -> bundle path


def add(c: Concept):
    if c.path in CONCEPTS:
        raise SystemExit(f"duplicate concept path {c.path}")
    CONCEPTS[c.path] = c
    return c


def link(path, anchor=""):
    return f"/{path}{anchor}"


def source_entry(rel, title=None):
    return {"id": slugify(f"tui-builder-{rel}"), "resource": gh_url(rel), "title": title or f"tui-builder: {rel} @ {REF}"}


# ---------------------------------------------------------------- markdown helpers

LINK_RE = re.compile(r"(!?)\[([^\]]*)\]\(([^)\s]+)((?:\s+\"[^\"]*\")?)\)")
SCHEME_RE = re.compile(r"^[a-zA-Z][a-zA-Z0-9+.-]*:")
FENCE_RE = re.compile(r"^\s*(```|~~~)")


def rewrite_links(text, src_rel, self_path=None):
    """Point every relative link at a bundle concept when the target is one,
    otherwise at GitHub pinned to REF. A link that resolves outside the repo
    is left as written: OKF permits broken links, and a guessed URL is worse."""
    out, fence = [], False

    def fix(m):
        bang, label, target, title = m.groups()
        if SCHEME_RE.match(target) or target.startswith("/"):
            return m.group(0)
        anchor = ""
        if "#" in target:
            target, a = target.split("#", 1)
            anchor = "#" + a
        if not target:
            if self_path and self_path == FILEMAP.get(src_rel):
                return m.group(0)
            target_rel = src_rel
        else:
            target_rel = posixpath.normpath(posixpath.join(posixpath.dirname(src_rel), target))
        if target_rel.startswith(".."):
            return m.group(0)
        key = target_rel.rstrip("/")
        if key in FILEMAP and not bang:
            new = link(FILEMAP[key], anchor)
        else:
            kind = "tree" if (ROOT / target_rel).is_dir() else "blob"
            new = gh_url(key, kind, anchor)
        return f"{bang}[{label}]({new}{title})"

    for line in text.split("\n"):
        if FENCE_RE.match(line):
            fence = not fence
            out.append(line)
            continue
        out.append(line if fence else LINK_RE.sub(fix, line))
    return "\n".join(out)


# docs/examples.md wraps each example in a zensical `--8<--` include, which
# only the docs site resolves. Every example already has a concept carrying
# its full YAML, so point there instead of inlining 56 configs into one page.
SNIPPET_BLOCK = re.compile(r'^\?\?\? example "([^"]+)"\n\n\s+```\w*\n\s+--8<-- "([^"]+)"\n\s+```\n', re.M)


SNIPPET_LINE = re.compile(r'^(\s*)--8<-- "([^"]+)"\s*$')


def replace_snippets(text):
    def sub(m):
        target = FILEMAP.get(m.group(2))
        return f"- {m.group(1)}: [full config]({link(target) if target else gh_url(m.group(2))})\n"

    # Any other include is inlined: the quickstart's starter config is a
    # golden file the tests keep current, so it is what `init` really writes.
    out = []
    for line in SNIPPET_BLOCK.sub(sub, text).split("\n"):
        m = SNIPPET_LINE.match(line)
        if m and (ROOT / m.group(2)).is_file():
            out += [m.group(1) + l if l else l for l in read(m.group(2)).rstrip("\n").split("\n")]
        else:
            out.append(line)
    return "\n".join(out)


def heading_level(line):
    m = re.match(r"^(#{1,6})\s", line)
    return len(m.group(1)) if m else 0


def split_lines_with_fences(text):
    """Yield (line, in_fence) so headings inside code blocks aren't headings."""
    fence = False
    for line in text.split("\n"):
        if FENCE_RE.match(line):
            fence = not fence
            yield line, True
            continue
        yield line, fence


def extract_section(text, heading, skip=()):
    """The body of `heading` (exact line) up to the next heading at the same or
    a higher level, with `skip` subsections (and their subtrees) removed."""
    lines = list(split_lines_with_fences(text))
    start = next((i for i, (l, f) in enumerate(lines) if not f and l.strip() == heading), None)
    if start is None:
        raise SystemExit(f"heading not found: {heading!r}")
    lvl = heading_level(heading)
    body, skipping = [], None
    for line, fence in lines[start + 1 :]:
        hl = 0 if fence else heading_level(line)
        if hl and hl <= lvl:
            break
        if skipping is not None:
            if hl and hl <= skipping:
                skipping = None
            else:
                continue
        if hl and line.strip() in skip:
            skipping = hl
            continue
        body.append(line)
    return lvl, "\n".join(body).strip("\n")


def shift_headings(text, by):
    out = []
    for line, fence in split_lines_with_fences(text):
        hl = 0 if fence else heading_level(line)
        if hl:
            line = "#" * max(1, min(6, hl + by)) + line[hl:]
        out.append(line)
    return "\n".join(out)


# ---------------------------------------------------------------- frontmatter + render


def dump_fm(d):
    return yaml.safe_dump(d, sort_keys=False, allow_unicode=True, width=1000).strip()


def split_fm(text):
    if not text.startswith("---\n"):
        return {}, text
    end = text.index("\n---", 4)
    return yaml.safe_load(text[4:end]) or {}, text[end + 4 :]


def render(c: Concept, at, verified=None):
    fm = {"type": c.fm["type"]}
    for k in ("title", "description", "resource", "tags", "status", "superseded_by"):
        if c.fm.get(k):
            fm[k] = c.fm[k]
    fm["generated"] = {"by": c.actor, "at": at}
    if verified:
        fm["verified"] = verified
    seen, uniq = set(), []
    for s in c.sources + c.fm.get("sources", []):
        if s["id"] not in seen:
            seen.add(s["id"])
            uniq.append(s)
    if uniq:
        fm["sources"] = uniq
    fm.update(c.extra)
    return f"---\n{dump_fm(fm)}\n---\n\n{c.body.strip()}\n"


OLD_REF = ""  # the ref the bundle on disk is pinned to


def meaningful(text):
    """Text with the parts that don't count as a meaningful change removed:
    the generated/verified blocks and the ref source links are pinned to."""
    fm, body = split_fm(text)
    fm.pop("generated", None)
    fm.pop("verified", None)
    text = dump_fm(fm) + body
    for r in {OLD_REF, REF} - {""}:
        text = re.sub(rf"(?<=/jsdrews/tui-builder/(?:blob|tree)/){re.escape(r)}(?=/)", "REF", text)
        text = re.sub(rf"(?<=@ ){re.escape(r)}(?!\w|\.\d)", "REF", text)
        text = re.sub(rf"(?<= at ){re.escape(r)}(?=\.)", "REF", text)
    return text


def render_with_history(rel, c, old):
    if old is None:
        return render(c, NOW)
    old_fm, _ = split_fm(old)
    verified = old_fm.get("verified")
    at = NOW
    prev = (old_fm.get("generated") or {}).get("at")
    if prev and meaningful(old) == meaningful(render(c, NOW, verified)):
        at = prev
    return render(c, at, verified)


# ---------------------------------------------------------------- glossary


def parse_glossary(text):
    entries, section = [], None
    lines = text.split("\n")
    i = 0
    while i < len(lines):
        line = lines[i]
        m = re.match(r"^###\s+(.*)", line)
        if m:
            section = m.group(1).strip()
            i += 1
            continue
        m = re.match(r"^\*\*(.+?)\*\*\s*(?:\(([^)]*)\))?:\s*$", line)
        if m and section:
            term, qual = m.group(1), m.group(2)
            i += 1
            block = []
            while i < len(lines) and lines[i].strip() and not re.match(r"^(\*\*|#)", lines[i]):
                block.append(lines[i])
                i += 1
            definition = " ".join(b for b in block if not b.startswith("_Avoid_"))
            avoid = " ".join(b[len("_Avoid_:") :].strip() for b in block if b.startswith("_Avoid_"))
            entries.append(dict(term=term, qual=qual, section=section, definition=definition, avoid=avoid))
            continue
        i += 1
    return entries


def autolink(text, terms, self_slug):
    """Link the first mention of each other glossary term. Inline code is left
    alone: `source` in backticks is a YAML key, not the term. Matching ignores
    case because the glossary fixes the meaning of everyday lowercase words
    (binding, cursor, input), and those are exactly the mentions to link."""
    done = set()
    parts = re.split(r"(`[^`]*`|\[[^\]]*\]\([^)]*\))", text)
    for name, slug, path in sorted(terms, key=lambda t: -len(t[0])):
        if slug == self_slug or path in done:
            continue
        pat = re.compile(r"(?<![\w/\-\[])(" + re.escape(name) + r"(?:s|es)?)(?![\w\-])", re.I)
        for idx, part in enumerate(parts):
            if part.startswith("`") or part.startswith("["):
                continue
            m = pat.search(part)
            if m:
                parts[idx] = part[: m.start()] + f"[{m.group(1)}]({link(path)})" + part[m.end() :]
                done.add(path)
                parts = re.split(r"(`[^`]*`|\[[^\]]*\]\([^)]*\))", "".join(parts))
                break
    return "".join(parts)


def build_glossary():
    entries = parse_glossary(read("CONTEXT.md"))
    counts = {}
    for e in entries:
        counts[e["term"]] = counts.get(e["term"], 0) + 1
    for e in entries:
        slug = slugify(e["term"] + (f" {e['qual']}" if e["qual"] else ""))
        if counts[e["term"]] > 1:
            slug = f"{slug}-{slugify(e['section'], 3)}"
        e["slug"] = slug
        e["path"] = f"glossary/{slug}.md"

    notes = SPEC.get("glossary_notes", {})
    terms = [(e["term"], e["slug"], e["path"]) for e in entries]
    for e in entries:
        title = e["term"] + (f" ({e['qual']})" if e["qual"] else "")
        others = [(t, s, p) for (t, s, p) in terms if t != e["term"] or s == e["slug"]]
        body = [f"# {title}", "", autolink(e["definition"], others, e["slug"])]
        if e["avoid"]:
            body += ["", f"**Avoid:** {e['avoid']}"]
        if e["path"] in notes:
            body += ["", resolve_tuilib_links(notes[e["path"]].strip())]
        body += ["", f"Glossary section: {e['section']}. From [CONTEXT.md]({gh_url('CONTEXT.md')})."]
        add(Concept(
            path=e["path"],
            fm={"type": "Glossary Term", "title": title, "description": first_sentence(e["definition"]),
                "tags": ["glossary", "tui-builder", slugify(e["section"])]},
            body="\n".join(body),
            sources=[source_entry("CONTEXT.md", "tui-builder glossary (CONTEXT.md)")],
        ))
    unused = set(notes) - {e["path"] for e in entries}
    if unused:
        raise SystemExit(f"glossary_notes for terms CONTEXT.md no longer has: {sorted(unused)}")


# ---------------------------------------------------------------- rules & AGENTS.md lists


def dedent_block(lines):
    rest = [l for l in lines[1:] if l.strip()]
    ind = min((len(l) - len(l.lstrip(" ")) for l in rest), default=0)
    return "\n".join([lines[0]] + [l[ind:] if l.strip() else "" for l in lines[1:]])


def list_items(text, start_heading, item_re):
    """Split the section under start_heading into top-level items matching
    item_re (each item runs until the next one or the next heading)."""
    _, sect = extract_section(text, start_heading)
    items, cur = [], None
    for line, fence in split_lines_with_fences(sect):
        m = None if fence else item_re.match(line)
        if m:
            if cur:
                items.append(cur)
            cur = {"m": m, "lines": [line]}
        elif cur is not None:
            if not fence and heading_level(line):
                items.append(cur)
                cur = None
            else:
                cur["lines"].append(line)
    if cur:
        items.append(cur)
    return items


def add_item_concepts(src, heading, folder, ctype, tags):
    text = read(src)
    for it in list_items(text, heading, re.compile(r"^- \*\*")):
        # A bold title can wrap onto the next line, so read it from the joined text.
        joined = " ".join(l.strip() for l in it["lines"])
        bold = re.search(r"\*\*(.+?)\*\*", joined).group(1).strip()
        title = plain(bold).rstrip(".")
        block = re.sub(r"^-\s+", "", dedent_block(it["lines"]).strip(), count=1)
        body = f"# {title}\n\n{rewrite_links(block, src)}\n\nFrom [{src}]({gh_url(src)}) § {plain(heading.lstrip('# '))}."
        add(Concept(path=f"{folder}/{slugify(title, 7)}.md",
                    fm={"type": ctype, "title": title, "description": first_sentence(bold),
                        "tags": tags + ["tui-builder"]},
                    body=body,
                    sources=[source_entry(src)]))


RULE_HEADING = re.compile(r"^### (?P<num>\w+)\. (?P<title>.+)$")


def build_rules():
    # Rules are "### 3a. Title" headings under "## Rules". They are numbered,
    # not ordered: 3a sits before 3 in the file, so keep the number in the path.
    text = read("AGENTS.md")
    _, sect = extract_section(text, "## Rules")
    for line, fence in split_lines_with_fences(sect):
        m = None if fence else RULE_HEADING.match(line)
        if not m:
            continue
        num, title = m.group("num"), plain(m.group("title")).rstrip(".")
        _, body = extract_section(sect, line.strip())
        full = f"Rule {num}: {title}"
        add(Concept(path=f"rules/rule-{num}-{slugify(title, 7)}.md",
                    fm={"type": "Architecture Rule", "title": full, "description": first_sentence(m.group("title")),
                        "tags": ["rule", "architecture", "tui-builder"]},
                    body=f"# {full}\n\n{rewrite_links(body, 'AGENTS.md')}\n\nFrom [AGENTS.md]({gh_url('AGENTS.md')}) § Rules.",
                    sources=[source_entry("AGENTS.md")]))
    add_item_concepts("AGENTS.md", "## Anti-patterns we've already encountered", "anti-patterns", "Anti-pattern",
                      ["anti-pattern"])
    add_item_concepts("AGENTS.md", "## Known limitations", "limitations", "Known Limitation", ["limitation"])
    add_item_concepts("AGENTS.md", "## Don't", "agent-guidance", "Agent Guidance", ["agent-guidance"])


# ---------------------------------------------------------------- go packages

STD_RE = re.compile(r"^[^./]+(/|$)")
GUIDANCE_TYPES = ("Architecture Rule", "Anti-pattern", "Known Limitation")


def go_packages():
    out = sh(["go", "list", "-f", "{{.ImportPath}}\t{{.Name}}\t{{.Dir}}\t{{join .Imports \" \"}}", "./..."])
    pkgs = []
    for line in out.strip().split("\n"):
        ip, name, d, imports = (line.split("\t") + [""])[:4]
        rel = Path(d).resolve().relative_to(ROOT).as_posix()
        pkgs.append(dict(ip=ip, name=name, rel=rel, imports=imports.split()))
    return pkgs


def go_doc(ip, short=False):
    # Fails for test-only packages, which have no documentation to show.
    return sh(["go", "doc"] + (["-short"] if short else []) + [ip], ok_fail=True)


def package_comment(ip):
    lines = go_doc(ip).split("\n")
    if lines and lines[0].startswith("package "):
        lines = lines[1:]
    out = []
    for l in lines:
        if re.match(r"^(func|type|const|var) ", l):
            break
        out.append(l)
    # Go doc headings ("# The model") would collide with the concept's own H1.
    return re.sub(r"^# ", "### ", "\n".join(out).strip(), flags=re.M)


def pkg_path(rel):
    return f"packages/{rel.replace('/', '-')}.md"


def mentions(rel):
    """Rules, anti-patterns and limitations that name the package."""
    pat = re.compile(r"(?<![\w/.-])" + re.escape(rel) + r"(?![\w-])")
    hits = [c for c in CONCEPTS.values() if c.fm["type"] in GUIDANCE_TYPES and pat.search(c.body)]
    return sorted(hits, key=lambda c: (GUIDANCE_TYPES.index(c.fm["type"]), natural(c.fm["title"])))


EXT_USERS: dict[str, set] = {}  # external concept path -> {package rel}


def build_packages(pkgs):
    ext = SPEC["externals_by_module"]
    lib = {p["ip"]: p for p in pkgs}
    importers = {}
    for p in pkgs:
        for i in p["imports"]:
            importers.setdefault(i, []).append(p)
    notes = SPEC.get("package_notes", {})
    tags_extra = SPEC.get("package_tags", {})

    def names(lst):
        return ", ".join(f"[{x['rel']}]({link(pkg_path(x['rel']))})" for x in lst)

    for ip, p in lib.items():
        rel = p["rel"]
        path = pkg_path(rel)
        doc = package_comment(ip) or "_No package documentation._"
        doc = rewrite_links(doc, rel + "/doc.go")
        kind = "Go Command" if p["name"] == "main" else "Go Package"
        body = [f"# {rel}", "", f"{'Command' if kind == 'Go Command' else 'Package'} `{ip}`.", ""]
        if path in notes:
            body += [resolve_tuilib_links(notes[path].strip()), ""]
        body += ["## Package documentation", "", doc, ""]

        own = [lib[i] for i in p["imports"] if i in lib]
        tl = [i for i in p["imports"] if i.startswith(TUILIB + "/")]
        third = [i for i in p["imports"] if i not in lib and not STD_RE.match(i) and not i.startswith(TUILIB + "/")]
        users = sorted(importers.get(ip, []), key=lambda x: x["rel"])
        dep = []
        if own:
            dep.append(f"It imports {names(own)}.")
        if tl:
            rendered = []
            for t in tl:
                sub = t[len(TUILIB) + 1 :]
                page = tuilib_pkg(sub)
                rendered.append(f"[{sub}]({tuilib_kb_url(page)})" if page else f"`{sub}`")
            EXT_USERS.setdefault(ext[TUILIB], set()).add(rel)
            dep.append(f"From [tuilib]({link(ext[TUILIB])}) {TUILIB_VERSION} it imports " + ", ".join(rendered) + ".")
        if third:
            rendered = []
            for t in third:
                mod = next((m for m in ext if t == m or t.startswith(m + "/")), None)
                rendered.append(f"[`{t}`]({link(ext[mod])})" if mod else f"`{t}`")
                if mod:
                    EXT_USERS.setdefault(ext[mod], set()).add(rel)
            dep.append("Third-party imports: " + ", ".join(rendered) + ".")
        if users:
            dep.append(f"Imported by {names(users)}.")
        if dep:
            body += ["## Dependencies", "", " ".join(dep), ""]
        rules = mentions(rel)
        if rules:
            body += ["## Guidance", ""] + [f"- {c.fm['type']}: [{c.fm['title']}]({link(c.path)})" for c in rules] + [""]
        if kind == "Go Package":
            api = go_doc(ip, short=True).strip()
            if api:
                body += ["## Exported API", "", "```go", api, "```", ""]
        body += [f"Source: [{rel}]({gh_url(rel, 'tree')}) at {REF}."]
        tags = ["go-package" if kind == "Go Package" else "go-command", "tui-builder"] + tags_extra.get(path, [])
        add(Concept(path=path,
                    fm={"type": kind, "title": rel,
                        "description": first_sentence(doc) if not doc.startswith("_No") else f"Go package {ip}.",
                        "resource": gh_url(rel, "tree"), "tags": tags},
                    body="\n".join(body),
                    sources=[{"id": slugify(f"tui-builder-{rel}-source"), "resource": gh_url(rel, "tree"),
                              "title": f"{ip} source @ {REF}"}],
                    extra={"x-okfgen-import-path": ip}))
    unused = (set(notes) | set(tags_extra)) - {pkg_path(p["rel"]) for p in pkgs}
    if unused:
        raise SystemExit(f"package_notes/package_tags for packages that no longer exist: {sorted(unused)}")


# ---------------------------------------------------------------- example configs


def example_files():
    return sorted((ROOT / "examples").glob("*.yaml"))


def register_examples():
    for f in example_files():
        FILEMAP[f"examples/{f.name}"] = f"examples/{f.stem}.md"


def kind_index():
    """(category, kind) -> concept path, from the kind_ref on authored concepts."""
    return {(c["kind_ref"]["category"], c["kind_ref"]["name"]): c["id"] + ".md"
            for c in SPEC["concepts"] if "kind_ref" in c}


EXAMPLE_USES: dict[tuple[str, str], list[str]] = {}


def build_examples():
    kidx = kind_index()
    for f in example_files():
        text = f.read_text()
        header = []
        for line in text.split("\n"):
            if line.startswith("#"):
                header.append(line[2:] if line.startswith("# ") else line[1:])
            elif line.strip():
                break
            elif header:
                break
        first = header[0] if header else f.name
        desc = first.split("—", 1)[1].strip() if "—" in first else first
        cfg = yaml.safe_load(text) or {}
        srcs = (cfg.get("data") or {}).get("sources") or {}
        comps = (cfg.get("tui") or {}).get("components") or {}
        acts = cfg.get("actions") or {}
        used = {
            "source": sorted({s["type"] for s in srcs.values() if isinstance(s, dict) and s.get("type")}),
            "component": sorted({c["type"] for c in comps.values() if isinstance(c, dict) and c.get("type")}),
            "action": sorted({(a.get("type") or "exec") for a in acts.values() if isinstance(a, dict)}),
        }
        path = FILEMAP[f"examples/{f.name}"]
        said = []
        for cat, label in (("source", "data sources of kind"), ("component", "components of kind"),
                           ("action", "actions of kind")):
            items = []
            for k in used[cat]:
                target = kidx.get((cat, k))
                if target:
                    EXAMPLE_USES.setdefault((cat, k), []).append(path)
                items.append(f"[`{k}`]({link(target)})" if target else f"`{k}`")
            if items:
                said.append(f"{label} " + ", ".join(items))
        body = [f"# {f.name}", "", desc, ""]
        if said:
            body += ["It declares " + "; ".join(said) + ".", ""]
        body += [f"Run it with `tui-builder examples/{f.name}`, or inspect its data layer with "
                 f"`wrangl examples/{f.name} --list`. See [tui-builder CLI]({link('docs/cli/tui-builder.md')}) "
                 f"and [wrangl]({link('docs/cli/wrangl.md')}).", ""]
        if len(header) > 1:
            body += ["## Header notes", "", "```text", "\n".join(header).strip(), "```", ""]
        body += ["## Config", "", "```yaml", text.rstrip(), "```"]
        tags = sorted(set(["example", "tui-builder"] + (used["source"] + used["component"])[:8]))
        add(Concept(path=path,
                    fm={"type": "Example Config", "title": f.name, "description": plain(desc),
                        "resource": gh_url(f"examples/{f.name}"), "tags": tags},
                    body="\n".join(body),
                    sources=[source_entry(f"examples/{f.name}")]))


# ---------------------------------------------------------------- documentation pages

DOC_SETS = [  # (glob, bundle dir, prefix stripped from the repo path)
    ("docs/**/*.md", "docs", "docs/"),
    ("verify/cursor-fetch-order/README.md", "docs/verify", "verify/"),
    (".cursor/skills/**/*.md", "agent-skills", ".cursor/skills/"),
]
SINGLE_DOCS = [("README.md", "docs/repo-readme.md"), ("CHANGELOG.md", "docs/changelog.md")]


def doc_target(bdir, tail):
    p = posixpath.join(bdir, tail)
    # index.md is reserved by OKF for directory listings.
    if posixpath.basename(p) == "index.md":
        p = posixpath.join(posixpath.dirname(p), "home.md")
    return re.sub(r"/([^/]+)/README\.md$", r"/\1.md", p) if "/verify/" in p else p


def register_docs():
    docs = []
    for pattern, bdir, strip in DOC_SETS:
        for f in sorted(ROOT.glob(pattern)):
            rel = f.relative_to(ROOT).as_posix()
            target = doc_target(bdir, rel[len(strip) :])
            FILEMAP[rel] = target
            docs.append((rel, target))
    for rel, target in SINGLE_DOCS:
        FILEMAP[rel] = target
        docs.append((rel, target))
    FILEMAP["CONTEXT.md"] = "glossary/index.md"
    return docs


def build_docs(docs):
    for rel, target in docs:
        fm_in, text = split_fm(read(rel))
        text = rewrite_links(replace_snippets(text.lstrip("\n")), rel, self_path=target)
        h1 = next((l[2:].strip() for l, f in split_lines_with_fences(text) if not f and l.startswith("# ")), None)
        title = fm_in.get("name") or h1 or posixpath.basename(rel)
        paras = [p for p in re.split(r"\n\s*\n", text)
                 if p.strip() and not p.lstrip().startswith(("#", "```", "|", "-", "!", "<", "Status:"))]
        desc = fm_in.get("description") or (first_sentence(paras[0]) if paras else title)
        status_line = re.search(r"^Status: (.+)$", "\n".join(text.split("\n")[:12]), re.M)
        if rel.startswith(".cursor/skills"):
            ctype = "Agent Skill" if rel.endswith("SKILL.md") else "Agent Skill Reference"
        elif rel == "CHANGELOG.md":
            ctype = "Changelog"
        elif status_line:
            ctype = "Design Document"
        else:
            ctype = "Documentation Page"
        extra = {"x-okfgen-repo-path": rel}
        status = None
        if status_line:
            raw = plain(status_line.group(1))
            extra["x-okfgen-design-status"] = raw
            status = "stable" if re.match(r"(implemented|built)", raw, re.I) else "draft"
        tags = ["docs", "tui-builder"] + [slugify(x) for x in Path(rel).parts[1:-1] if not x.startswith(".")]
        add(Concept(path=target,
                    fm={"type": ctype, "title": title, "description": desc,
                        "resource": gh_url(rel), "tags": tags, "status": status},
                    body=text, sources=[source_entry(rel)], extra=extra))


# ---------------------------------------------------------------- authored concepts


def module_versions():
    out = sh(["go", "list", "-m", "-f", "{{.Path}}\t{{.Version}}", "all"])
    return dict(l.split("\t") for l in out.strip().split("\n") if "\t" in l)


def build_authored(versions):
    for c in SPEC["concepts"]:
        path = c["id"] + ".md"
        version = versions.get(c["module"]) if c.get("module") else None
        if c.get("module") and not version:
            raise SystemExit(f"{c['id']}: {c['module']} is not in go.mod")

        def fill(s):
            s = s.replace("{ref}", REF)
            return s.replace("{version}", version) if version else s

        body = [f"# {c['title']}", "", fill(c.get("body", "").strip())]
        sources = [{k: fill(v) for k, v in s.items()} for s in c.get("sources", [])]
        footnotes = []
        for e in c.get("embed", []):
            f, heading = e["file"], e["heading"]
            lvl, sect = extract_section(read(f), heading, tuple(e.get("skip", [])))
            sect = rewrite_links(shift_headings(sect, 3 - (lvl + 1)), f)
            sid = slugify(f"tui-builder-{f}")
            sources.append(source_entry(f))
            label = e.get("as") or plain(heading.lstrip("# "))
            pointer = f"[{f}]({link(FILEMAP[f])})" if f in FILEMAP else f"[{f}]({gh_url(f)})"
            body += ["", f"## {label}", "",
                     f"_Excerpt from {pointer} § {plain(heading.lstrip('# '))} @ {REF}._[^{sid}]", "", sect]
            footnotes.append(f"[^{sid}]: tui-builder: {f} @ {REF}")
        kref = c.get("kind_ref")
        if kref and EXAMPLE_USES.get((kref["category"], kref["name"])):
            ex = EXAMPLE_USES[(kref["category"], kref["name"])]
            body += ["", "## Examples", "", "Example configs that use it: " + ", ".join(
                f"[{posixpath.basename(p)[:-3]}]({link(p)})" for p in ex) + "."]
        if path in EXT_USERS:
            body += ["", "## Imported by", "", "Packages that import it directly: " + ", ".join(
                f"[{rel}]({link(pkg_path(rel))})" for rel in sorted(EXT_USERS[path])) + "."]
        if footnotes:
            body += [""] + sorted(set(footnotes))
        fm = {k: fill(c[k]) if isinstance(c[k], str) else c[k]
              for k in ("type", "title", "description", "tags", "resource", "status", "superseded_by") if k in c}
        extra = dict(c.get("extra", {}))
        if version:
            extra["x-okfgen-version"] = version
        add(Concept(path=path, fm=fm, body=resolve_tuilib_links("\n".join(body)),
                    actor=c.get("actor", SPEC["author_actor"]), sources=sources, extra=extra))


# ---------------------------------------------------------------- indexes


def natural(s):
    return [int(x) if x.isdigit() else x for x in re.split(r"(\d+)", s.lower())]


def build_indexes(root_fm):
    """One index.md per directory: subdirectories first, then concepts, each
    with its description (the progressive-disclosure listing of OKF §8)."""
    dirs = {}
    for p in CONCEPTS:
        parts = p.split("/")
        for i in range(len(parts)):
            d = "/".join(parts[:i])
            dirs.setdefault(d, set())
            dirs[d].add(("file", p) if i == len(parts) - 1 else ("dir", "/".join(parts[: i + 1])))
    ddesc = SPEC["dirs"]
    out = {}
    for d, kids in dirs.items():
        meta = ddesc.get(d, {})
        title = meta.get("title") or (posixpath.basename(d) or SPEC["bundle"]["title"])
        lines = [f"# {title}", ""]
        if meta.get("intro"):
            lines += [meta["intro"].strip(), ""]
        subdirs = sorted(k for t, k in kids if t == "dir")
        files = sorted((k for t, k in kids if t == "file"), key=lambda k: (natural(CONCEPTS[k].fm.get("title", k)), k))
        if subdirs:
            if files:
                lines += ["## Sections", ""]
            for s in subdirs:
                sm = ddesc.get(s, {})
                desc = sm.get("description", "")
                lines.append(f"- [{sm.get('title', posixpath.basename(s))}](./{posixpath.basename(s)}/index.md)"
                             + (f" - {desc}" if desc else ""))
            lines.append("")
        if files:
            if subdirs:
                lines += ["## Concepts", ""]
            for f in files:
                c = CONCEPTS[f]
                lines.append(f"- [{c.fm.get('title', f)}](./{posixpath.basename(f)})"
                             + (f" - {c.fm['description']}" if c.fm.get("description") else ""))
        text = "\n".join(lines).rstrip() + "\n"
        if d == "":
            text = f"---\n{dump_fm(root_fm)}\n---\n\n" + text
        out[f"{d}/index.md" if d else "index.md"] = text
    return out


# ---------------------------------------------------------------- main


def existing():
    files = {}
    if BUNDLE.exists():
        for p in BUNDLE.rglob("*.md"):
            rel = p.relative_to(BUNDLE).as_posix()
            if not rel.startswith(".") and rel != "log.md":
                files[rel] = p.read_text()
    return files


def latest_tag():
    out = sh(["git", "tag", "-l", "v[0-9]*.[0-9]*.[0-9]*", "--sort=-v:refname"]).split()
    return out[0] if out else "main"


def main():
    global REF, OLD_REF, TUILIB_VERSION, TUILIB_KB
    ap = argparse.ArgumentParser()
    ap.add_argument("--ref", help="tag to pin source links to (default: the one kb/index.md names)")
    ap.add_argument("--check", action="store_true", help="exit 1 if kb/ differs from what would be generated")
    args = ap.parse_args()

    old = existing()
    old_root, _ = split_fm(old.get("index.md", ""))
    OLD_REF = old_root.get(REF_KEY, "")
    REF = args.ref or OLD_REF or latest_tag()

    versions = module_versions()
    TUILIB_VERSION = versions[TUILIB]
    TUILIB_KB = Path(sh(["go", "list", "-m", "-f", "{{.Dir}}", TUILIB]).strip()) / "kb"
    if not TUILIB_KB.is_dir():
        raise SystemExit(f"tuilib {TUILIB_VERSION} ships no kb/ (looked in {TUILIB_KB}); run `go mod download`")

    pkgs = go_packages()
    for p in pkgs:
        FILEMAP[p["rel"]] = pkg_path(p["rel"])
    register_examples()
    docs = register_docs()
    build_glossary()
    build_rules()
    build_docs(docs)
    build_packages(pkgs)
    build_examples()
    build_authored(versions)

    out = {rel: render_with_history(rel, c, old.get(rel)) for rel, c in CONCEPTS.items()}
    b = SPEC["bundle"]
    root_fm = {**old_root, "okf_version": "0.3", "title": b["title"], "description": b["description"],
               REF_KEY: REF, "x-tuilib-version": TUILIB_VERSION}
    out.update(build_indexes(root_fm))

    changed = sorted(r for r in out if old.get(r) != out[r])
    removed = sorted(set(old) - set(out))
    if args.check:
        if changed or removed:
            for r in changed:
                print(f"stale: kb/{r}")
            for r in removed:
                print(f"remove: kb/{r}")
            print("kb/ is out of date; run `task kb:generate` and commit the result.", file=sys.stderr)
            sys.exit(1)
        print(f"kb/ is up to date ({len(CONCEPTS)} concepts, links @ {REF}, tuilib {TUILIB_VERSION})")
        return

    for r in removed:
        (BUNDLE / r).unlink()
    for r in changed:
        dest = BUNDLE / r
        dest.parent.mkdir(parents=True, exist_ok=True)
        dest.write_text(out[r])
    for d in sorted((p for p in BUNDLE.rglob("*") if p.is_dir()), reverse=True):
        if not any(d.iterdir()):
            d.rmdir()
    types = {}
    for c in CONCEPTS.values():
        types[c.fm["type"]] = types.get(c.fm["type"], 0) + 1
    print(f"{len(CONCEPTS)} concepts, links @ {REF}, tuilib {TUILIB_VERSION}: "
          f"{len(changed)} written, {len(removed)} removed")
    for t, n in sorted(types.items(), key=lambda x: -x[1]):
        print(f"  {n:4d}  {t}")


if __name__ == "__main__":
    main()
