package main

import (
	"context"
	"runtime/debug"
	"strings"

	"github.com/xo/hail/applet"
	"github.com/xo/usql/cli"
	"github.com/xo/usql/text"
)

// init gives usql the version of its own module. Without it, usql takes the
// version of the main module, which is this demo.
func init() {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return
	}
	for _, dep := range info.Deps {
		if dep.Path == "github.com/xo/usql" {
			text.CommandVersion = strings.TrimPrefix(dep.Version, "v")
			return
		}
	}
}

// usqlCommand is usql as a command of the hail shell. The shell runs it in
// its own process in the browser, so usql takes its command line, its
// streams, its terminal, its directory, its environment, its files and the
// programs it runs from the invocation, and from nothing of the process
// (usql's D9).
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
		// usql reads and writes the files of the shell, and runs its
		// programs, such as sh for \! and nano for \e
		Files:  shellFiles{inv},
		Runner: shellRunner{inv},
	}
	if cfg.Env == nil {
		cfg.Env = []string{}
	}
	// the editor of \e is nano, which the shell has, unless the
	// environment names another
	if _, ok := inv.Env.Lookup("EDITOR"); !ok {
		if _, err := inv.LookPath("nano"); err == nil {
			cfg.Env = append(cfg.Env, "EDITOR=nano")
		}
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
