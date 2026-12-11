package main

import (
	"context"

	"github.com/xo/hail/applet"
	"github.com/xo/usql/cli"
)

// usqlCommand is usql as a command of the hail shell. The shell runs it in
// its own process in the browser, so usql takes its command line, its
// streams, its terminal, its directory and its environment from the
// invocation, and from nothing of the process (usql's D9).
var usqlCommand = &applet.Command{
	Name: "usql",
	Run:  runUsql,
}

// runUsql runs usql for the invocation inv, and returns its exit status.
// When the standard input or output of inv is the terminal, usql edits its
// lines on the terminal. Otherwise it reads a script from the standard input,
// as `usql < file` does. The environment of inv goes into the process while
// usql runs, which is safe in the browser, where nothing else reads it.
func runUsql(ctx context.Context, inv *applet.Invocation) applet.Result {
	cfg := cli.Config{
		Args:   inv.Args,
		Stdin:  inv.Stdin,
		Stdout: inv.Stdout,
		Stderr: inv.Stderr,
		Dir:    inv.Dir,
		Env:    inv.Env,
	}
	if cfg.Env == nil {
		cfg.Env = []string{}
	}
	// usql edits lines on the terminal only when both its input and its
	// output are the terminal. In a pipe, it reads the standard input.
	if inv.IsTerminal(0) && inv.IsTerminal(1) {
		s, err := inv.OpenSession(inv.Stdin, inv.Stdout)
		if err != nil {
			inv.Error(err)
			return applet.Exit(1)
		}
		// closing the session gives the terminal back to the line editor of
		// the shell, and ends a read of rline that still waits
		defer s.Close()
		cfg.Terminal = s.Terminal(ctx, inv.Stdout)
	}
	return applet.Exit(cli.Main(ctx, cfg))
}
