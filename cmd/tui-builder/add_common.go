package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/jsdrews/tui-builder/internal/columns"
	"github.com/jsdrews/tui-builder/internal/scaffold"
)

// addFlags are the flags add exec and add http share, and the output
// step they end with.
type addFlags struct {
	noRun      bool
	timeout    time.Duration
	root       string
	maxColumns int
	noStyle    bool
	params     []string
	noInputs   bool
	cols       string
	component  string
	name       string
	title      string
	refresh    time.Duration
	follow     bool
	noFollow   bool
	totalPath  string
	cursorPath string
	into       string
	place      string
	output     string
	force      bool

	old     []byte // the --into config
	inPlace bool   // -o names the --into file
}

// register adds the shared flags; what is "command" or "request".
func (f *addFlags) register(cmd *cobra.Command, what string) {
	cmd.Flags().BoolVar(&f.noRun, "no-run", false, "don't run the "+what+"; write the source with an auto inspector")
	cmd.Flags().DurationVar(&f.timeout, "timeout", 0, "how long the "+what+" may run (default 10s); also written to the source")
	cmd.Flags().StringVar(&f.root, "root", "", "dot-path to the list of rows, when the output has several")
	cmd.Flags().IntVar(&f.maxColumns, "max-columns", columns.DefaultMax, "how many columns to keep; the rest are written commented out")
	cmd.Flags().BoolVar(&f.noStyle, "no-style", false, "write no bold, colour rules or widths")
	paramWhat := "the argument equal to VALUE"
	if what == "request" {
		paramWhat = "the path segment, query value, header or body value equal to VALUE"
	}
	cmd.Flags().StringArrayVar(&f.params, "param", nil, "NAME=VALUE[:TYPE]: make "+paramWhat+" a parameter (repeatable)")
	cmd.Flags().BoolVar(&f.noInputs, "no-inputs", false, "write --param parameters without input fields")
	cmd.Flags().StringVar(&f.cols, "columns", "", "path[=Title],…: the columns, in order, instead of ranking")
	cmd.Flags().StringVar(&f.component, "component", "", "table, list, inspector, eventlog or logview (default inferred)")
	cmd.Flags().StringVar(&f.name, "name", "", "the source's and component's name (default from the "+what+")")
	cmd.Flags().StringVar(&f.title, "title", "", "the component's title (default the name, title-cased)")
	cmd.Flags().DurationVar(&f.refresh, "refresh", 0, "poll the "+what+" on this interval (default fetch once)")
	cmd.Flags().BoolVar(&f.follow, "follow", false, "the "+what+" streams: sample it at once and write follow: true")
	cmd.Flags().BoolVar(&f.noFollow, "no-follow", false, "the "+what+" finishes, however long it runs (up to --timeout)")
	cmd.Flags().StringVar(&f.totalPath, "total-path", "", "where a seekable window's total is (default inferred)")
	if what == "command" {
		cmd.Flags().StringVar(&f.cursorPath, "cursor-path", "", "each item's cursor, for an anchored window (default inferred)")
	}
	cmd.Flags().StringVar(&f.into, "into", "", "add the source and component to this config, and print the result")
	cmd.Flags().StringVar(&f.place, "place", "", "with --into: stack, tab or screen (default by the config's shape)")
	cmd.Flags().StringVarP(&f.output, "output", "o", "", "write the config to this file instead of stdout; the --into file edits it in place")
	cmd.Flags().BoolVar(&f.force, "force", false, "overwrite an existing -o file")
}

// options checks the shared flags and reads them into ExecOptions.
func (f *addFlags) options() (scaffold.ExecOptions, error) {
	if f.into == "" && f.place != "" {
		return scaffold.ExecOptions{}, usagef("--place goes with --into: it says where in that config the component goes")
	}
	if f.place != "" && !slices.Contains(scaffold.Places, f.place) {
		return scaffold.ExecOptions{}, usagef("--place %s: want one of %s", f.place, strings.Join(scaffold.Places, ", "))
	}
	// -o naming the --into file edits it in place: no --force, since
	// overwriting it is the point.
	f.inPlace = f.into != "" && f.output != "" && samePath(f.into, f.output)
	if !f.inPlace {
		if err := refuseExisting(f.output, f.force); err != nil {
			return scaffold.ExecOptions{}, err
		}
	}
	if f.into != "" {
		b, err := os.ReadFile(f.into)
		if err != nil {
			return scaffold.ExecOptions{}, err
		}
		f.old = b
	}
	if f.maxColumns < 1 {
		return scaffold.ExecOptions{}, usagef("--max-columns %d: keep at least one column", f.maxColumns)
	}
	opts := scaffold.ExecOptions{
		Timeout: f.timeout, Root: f.root, MaxColumns: f.maxColumns, NoStyle: f.noStyle,
		NoInputs: f.noInputs, Component: f.component, Name: f.name, Title: f.title, Refresh: f.refresh,
	}
	for _, s := range f.params {
		p, err := scaffold.ParseParam(s)
		if err != nil {
			return opts, usageError{err}
		}
		opts.Params = append(opts.Params, p)
	}
	if f.noInputs && len(f.params) == 0 {
		return opts, usagef("--no-inputs: there's no --param to leave without an input field")
	}
	if f.cols != "" {
		specs, err := scaffold.ParseColumns(f.cols)
		if err != nil {
			return opts, usageError{err}
		}
		opts.Columns = specs
	}
	if f.component != "" && !slices.Contains(scaffold.Components, f.component) {
		return opts, usagef("--component %s: want one of %s", f.component, strings.Join(scaffold.Components, ", "))
	}
	opts.Window = scaffold.WindowOptions{TotalPath: f.totalPath, CursorPath: f.cursorPath}
	if f.follow && f.noFollow {
		return opts, usagef("--follow and --no-follow: pick one")
	}
	switch {
	case f.follow:
		opts.Follow = scaffold.FollowYes
	case f.noFollow:
		opts.Follow = scaffold.FollowNo
	}
	if f.refresh < 0 {
		return opts, usagef("--refresh %s: want a positive interval, like 30s", f.refresh)
	}
	return opts, nil
}

// emit reports res on stderr, then prints or writes it, or splices it
// into the --into config.
func (f *addFlags) emit(cmd *cobra.Command, res scaffold.Result) error {
	for _, w := range res.Warnings {
		fmt.Fprintln(cmd.ErrOrStderr(), "warning:", w)
	}
	for _, line := range res.Summary {
		fmt.Fprintln(cmd.ErrOrStderr(), "  "+line)
	}
	exports := func(names []string) {
		if len(names) > 0 {
			fmt.Fprintf(cmd.ErrOrStderr(), "before it runs: export %s\n", strings.Join(names, " "))
		}
	}
	if f.into == "" {
		exports(res.Exports)
		return writeOutput(cmd, f.output, res.Config, f.force)
	}
	sp, err := scaffold.SpliceInto(f.old, res, f.place, filepath.Dir(f.into))
	if err != nil {
		return fmt.Errorf("%s: %w", f.into, err)
	}
	for _, n := range sp.Notes {
		fmt.Fprintln(cmd.ErrOrStderr(), "note:", n)
	}
	exports(sp.Exports)
	switch {
	case f.output == "":
		return writeOutput(cmd, "", sp.New, f.force)
	case f.inPlace:
		err = scaffold.WriteAtomic(f.into, sp.New)
	default:
		err = writeFile(f.output, sp.New, f.force)
	}
	if err != nil {
		return err
	}
	fmt.Fprintf(cmd.ErrOrStderr(), "%s in %s\n", sp.Summary, f.output)
	return nil
}
