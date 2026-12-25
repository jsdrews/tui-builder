package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"

	"github.com/jsdrews/tui-builder/internal/scaffold"
)

func newAddExecCmd() *cobra.Command {
	var (
		f       addFlags
		windows []string
		growing bool
		every   time.Duration
	)
	cmd := &cobra.Command{
		Use:   "exec [flags] -- <command> [args…]",
		Short: "Run a command, sample its JSON, and print a config that shows it.",
		Long: `exec runs the command once, reads the JSON it prints, and prints a
complete config: an exec source for the command and a table (or, for a
single object, an inspector) that shows it. -o writes it to a file
instead.

With --into, it adds the source and component to that config and prints
the result; -o names where to write it, which can be the same file:

  tui-builder add exec --into app.yaml -- kubectl get pods -o json | diff app.yaml -
  tui-builder add exec --into app.yaml -o app.yaml -- kubectl get pods -o json

The command goes after --, exactly as it should run: no shell, so pipes
and redirects need an explicit sh -c "…".`,
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 || cmd.ArgsLenAtDash() != 0 {
				return usagef("put the command after --: tui-builder add exec -- kubectl get pods -o json")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, argv []string) error {
			opts, err := f.options()
			if err != nil {
				return err
			}
			opts.Argv = argv
			opts.Window.Growing, opts.Window.FollowEvery = growing, every
			for _, s := range windows {
				m, err := scaffold.ParseWindow(s)
				if err != nil {
					return usageError{err}
				}
				opts.Window.Marks = append(opts.Window.Marks, m)
			}
			if f.follow && (len(windows) > 0 || growing) {
				return usagef("--follow and a window: a stream isn't paged")
			}
			if f.follow && f.refresh > 0 {
				return usagef("--refresh polls a command that finishes, and --follow says this one streams")
			}
			var res scaffold.Result
			if f.noRun {
				res, err = scaffold.ExecConfigNoRun(opts)
			} else {
				sample := scaffold.SampleArgv(argv)
				fmt.Fprintln(cmd.ErrOrStderr(), "running:", scaffold.ShellJoin(sample))
				ctx, stop := signal.NotifyContext(cmdContext(cmd), os.Interrupt)
				defer stop()
				var out scaffold.Output
				if out, err = scaffold.Run(ctx, sample, f.timeout, opts.Follow); err != nil {
					return err
				}
				res, err = scaffold.ExecConfig(opts, out)
			}
			if err != nil {
				return err
			}
			return f.emit(cmd, res)
		},
	}
	f.register(cmd, "command")
	cmd.Flags().StringArrayVar(&windows, "window", nil, "TOKEN=VALUE: make the argument equal to VALUE a window token (offset, limit, search, sort, sort_dir, cursor, dir, filter.NAME; repeatable)")
	cmd.Flags().BoolVar(&growing, "growing", false, "the eventlog's set is still gaining items: follow the newest")
	cmd.Flags().DurationVar(&every, "follow-every", 0, "how often a growing window is polled (default 2s)")
	goneFlags(cmd, map[string]string{"dry-run": "add exec prints the config unless -o names a file; to see what --into changes, pipe it to diff FILE -"})
	return cmd
}

// samePath is whether a and b name the same file.
func samePath(a, b string) bool {
	if ia, err := os.Stat(a); err == nil {
		if ib, err := os.Stat(b); err == nil {
			return os.SameFile(ia, ib)
		}
	}
	return filepath.Clean(a) == filepath.Clean(b)
}

// cmdContext is the context a command runs under, or Background when
// Cobra was started without one.
func cmdContext(cmd *cobra.Command) context.Context {
	if ctx := cmd.Context(); ctx != nil {
		return ctx
	}
	return context.Background()
}
