package main

import (
	"fmt"
	"os"
	"os/signal"
	"strings"

	"github.com/spf13/cobra"

	"github.com/jsdrews/tui-builder/internal/datasource"
	"github.com/jsdrews/tui-builder/internal/scaffold"
)

func newAddHTTPCmd() *cobra.Command {
	var (
		f        addFlags
		headers  []string
		user     string
		windows  []string
		noPaging bool
		maxPages int
	)
	cmd := &cobra.Command{
		Use:   "http [flags] <url> | http [flags] -- curl [curl flags] <url>",
		Short: "Make one HTTP request, sample its JSON, and print a config that shows it.",
		Long: `http sends one request, reads the JSON it answers, and prints a complete
config: an http source for the request and a table (or, for a single
object, an inspector) that shows it. -o writes it to a file instead.

The request is a URL, or a curl command after --. The curl command is
read, not run: its method, headers, body, user and cookies become the
source's, and add http sends the request itself, as the source will.

  tui-builder add http https://api.github.com/repos/cli/cli/issues
  tui-builder add http -- curl -s -H "Authorization: Bearer $GH_TOKEN" https://api.github.com/user/repos

No credential is written to the config: each becomes ${env.NAME}, a
variable already set to that value if there is one, and app.env declares
it. Paging is read from the response: a total with page or offset and
size parameters is a window; a Link header, a next URL or a cursor is a
walk of every page.

An MCP tools/call (a JSON-RPC body) reads its rows from the tool's
structuredContent, or from the JSON in its text.

With --into, it adds the source and component to that config, extending
a preset there whose url the request starts with.`,
		Args: func(cmd *cobra.Command, args []string) error {
			dash := cmd.ArgsLenAtDash()
			switch {
			case dash == 0 && len(args) > 0:
				return nil
			case dash < 0 && len(args) == 1:
				return nil
			}
			return usagef("give one URL, or a curl command after --: tui-builder add http -- curl -s https://…")
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			opts, err := f.options()
			if err != nil {
				return err
			}
			var req scaffold.Request
			if cmd.ArgsLenAtDash() == 0 {
				req, err = scaffold.ParseCurl(args)
			} else {
				req, err = scaffold.URLRequest(args[0])
			}
			if err != nil {
				return usageError{err}
			}
			for _, h := range headers {
				name, value, ok := strings.Cut(h, ":")
				if !ok {
					return usagef("--header %q: want 'Name: value'", h)
				}
				req.Headers = append(req.Headers, [2]string{strings.TrimSpace(name), strings.TrimSpace(value)})
			}
			if user != "" {
				req.User = user
			}
			if f.timeout == 0 && req.Timeout > 0 {
				opts.Timeout = req.Timeout
			}
			hopts := scaffold.HTTPOptions{ExecOptions: opts, Request: req, NoPaging: noPaging, MaxPages: maxPages, Environ: os.Environ()}
			for _, s := range windows {
				r, err := scaffold.ParseWindowRole(s)
				if err != nil {
					return usageError{err}
				}
				hopts.Roles = append(hopts.Roles, r)
			}
			switch {
			case f.follow && len(windows) > 0:
				return usagef("--follow and a window: a stream isn't paged")
			case noPaging && len(windows) > 0:
				return usagef("--no-paging and --window: pick one")
			case maxPages < 0:
				return usagef("--max-pages %d: want a positive number", maxPages)
			case f.follow && f.refresh > 0:
				return usagef("--refresh polls a request that finishes, and --follow says this one streams")
			}
			var res scaffold.Result
			if f.noRun {
				res, err = scaffold.HTTPConfigNoRun(hopts)
			} else {
				probe, err := scaffold.HTTPProbeSource(req)
				if err != nil {
					return err
				}
				if opts.Timeout > 0 {
					probe.Timeout = opts.Timeout.String()
				}
				probe.Follow = opts.Follow == scaffold.FollowYes
				method := req.Method
				if method == "" {
					method = map[bool]string{true: "POST", false: "GET"}[req.Body != ""]
				}
				fmt.Fprintln(cmd.ErrOrStderr(), "requesting:", method, redactURL(req.URL))
				ctx, stop := signal.NotifyContext(cmdContext(cmd), os.Interrupt)
				defer stop()
				window := scaffold.StreamWindow
				if opts.Follow == scaffold.FollowNo {
					window = 0 // it ends: read it all
				}
				got, err := datasource.Probe(ctx, probe, window, scaffold.StreamLines)
				if err != nil {
					return err
				}
				if opts.Follow == scaffold.FollowNo {
					got.Stream = false
				}
				res, err = scaffold.HTTPConfig(hopts, got)
				if err != nil {
					return err
				}
				return f.emit(cmd, res)
			}
			if err != nil {
				return err
			}
			return f.emit(cmd, res)
		},
	}
	f.register(cmd, "request")
	cmd.Flags().StringArrayVar(&headers, "header", nil, "'Name: value' sent with the request (repeatable); a credential is written as ${env.NAME}")
	cmd.Flags().StringVar(&user, "user", "", "USER[:PASS] for basic auth, written as ${env.NAME}")
	cmd.Flags().StringArrayVar(&windows, "window", nil, "ROLE=PARAM: the query parameter for a window role (page, offset, limit, search, sort; repeatable)")
	cmd.Flags().BoolVar(&noPaging, "no-paging", false, "sample one page, and write no paginate: or window:")
	cmd.Flags().IntVar(&maxPages, "max-pages", 0, "for a walk, how many pages it reads (default the source's 20)")
	return cmd
}

// redactURL is a URL with credentials in its query replaced by "…".
func redactURL(u string) string {
	parts := scaffold.RedactCurl([]string{"curl", u})
	return parts[1]
}
