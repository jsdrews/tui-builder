#!/usr/bin/env python3
# /// script
# requires-python = ">=3.11"
# dependencies = ["pyyaml"]
# ///
"""Checks on kb/ beyond the official OKF validator.

Errors (exit 1):
  * frontmatter that doesn't parse as a mapping, or reserved files with it
  * in-bundle links that don't resolve
  * footnotes with no definition, or no matching sources id
  * an internal/… or cmd/… path that doesn't exist in the repo, outside design
    documents and the changelog, which describe proposals and history
  * x-tui-builder-version that isn't the newest release tag (with --version)
"""

import argparse
import posixpath
import re
import subprocess
import sys
from pathlib import Path

import yaml

ROOT = Path(__file__).resolve().parents[2]
B = ROOT / "kb"
LINK = re.compile(r"(?<!!)\[[^\]]*\]\(([^)\s]+)\)")
FENCE = re.compile(r"^\s*(```|~~~)")
REPO_PATH = re.compile(r"(?<![\w/.-])((?:internal|cmd)/[a-z][a-z0-9-]*(?:/[a-z][a-z0-9_-]*)*)(?![\w-])")
HISTORY = {"Design Document", "Changelog"}
# Paths AGENTS.md names as worked examples of code you might add.
HYPOTHETICAL = {"internal/datasource/sse"}

ap = argparse.ArgumentParser()
ap.add_argument("--version", action="store_true", help="also require links pinned to the newest release tag")
args = ap.parse_args()

errors = []
files = [p for p in B.rglob("*.md") if not any(x.startswith(".") for x in p.relative_to(B).parts)]
for p in files:
    rel = p.relative_to(B).as_posix()
    t = p.read_text()
    has_fm = t.startswith("---\n")
    fm, body = {}, t
    if p.name in ("index.md", "log.md") and rel != "index.md":
        if has_fm:
            errors.append(f"reserved file with frontmatter: {rel}")
    elif not has_fm and p.name != "log.md":
        errors.append(f"no frontmatter: {rel}")
    if has_fm:
        end = t.index("\n---", 4)
        try:
            fm = yaml.safe_load(t[4:end])
        except yaml.YAMLError as e:
            errors.append(f"unparseable frontmatter: {rel}: {e}")
            continue
        if not isinstance(fm, dict):
            errors.append(f"frontmatter is not a mapping: {rel}")
            continue
        body = t[end + 4 :]
        if p.name != "index.md" and not fm.get("type"):
            errors.append(f"no type: {rel}")
        refs = set(re.findall(r"\[\^([^\]]+)\](?!:)", body))
        defs = set(re.findall(r"^\[\^([^\]]+)\]:", body, re.M))
        ids = {s.get("id") for s in (fm.get("sources") or []) if isinstance(s, dict)}
        for r in sorted(refs - defs):
            errors.append(f"footnote [^{r}] has no definition: {rel}")
        # Verbatim pages keep their own footnotes, which cite nothing in sources.
        if fm.get("type") not in ("Documentation Page", "Agent Skill", "Agent Skill Reference"):
            for r in sorted((refs & defs) - ids):
                errors.append(f"footnote [^{r}] has no matching sources id: {rel}")

    fence = False
    named = set()
    for line in body.split("\n"):
        if FENCE.match(line):
            fence = not fence
            continue
        # Drop URLs first: a GitHub link contains internal/… paths of its own,
        # and those are checked by resolving, not by name.
        named.update(REPO_PATH.findall(re.sub(r"https?://\S+", "", line)))
        if fence:
            continue
        for target in LINK.findall(line):
            if re.match(r"^[a-zA-Z][a-zA-Z0-9+.-]*:", target) or target.startswith("#"):
                continue
            path = target.split("#")[0]
            res = posixpath.normpath(path.lstrip("/") if path.startswith("/") else posixpath.join(posixpath.dirname(rel), path))
            if not res.startswith("..") and not (B / res).exists():
                errors.append(f"broken link {target}: {rel}")
    if fm.get("type") not in HISTORY:
        for n in sorted(named - HYPOTHETICAL):
            if not any((ROOT / x).exists() for x in (n, n + ".go", n + ".md")):
                errors.append(f"names {n}, which doesn't exist: {rel}")

if args.version:
    root_fm = yaml.safe_load((B / "index.md").read_text().split("\n---", 1)[0][4:])
    tags = subprocess.run(["git", "tag", "-l", "v[0-9]*.[0-9]*.[0-9]*", "--sort=-v:refname"],
                          cwd=ROOT, capture_output=True, text=True).stdout.split()
    pinned = root_fm.get("x-tui-builder-version")
    if not tags:
        errors.append("no release tags found (fetch them: git fetch --tags)")
    elif pinned != tags[0]:
        errors.append(f"kb/index.md pins {pinned}, newest release is {tags[0]}; run `task kb:generate -- --ref {tags[0]}`")

for e in errors:
    print(e)
print(f"{len(files)} files; {len(errors)} errors")
sys.exit(1 if errors else 0)
