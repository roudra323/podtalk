package cli

import (
	"context"
	"fmt"
	"io"
)

// Exit codes returned by Run. The full table is in docs/coding-standards.md.
const (
	exitOK    = 0
	exitUsage = 2
)

// Options holds everything the CLI needs from the outside world, so tests can
// run commands without touching the real process.
type Options struct {
	Args    []string // command-line arguments without the program name
	Stdout  io.Writer
	Stderr  io.Writer
	Version string
}

// Run executes one podtalk command and returns the process exit code.
func Run(ctx context.Context, opts Options) int {
	root := newRootCommand(opts.Version)
	root.SetArgs(opts.Args)
	root.SetOut(opts.Stdout)
	root.SetErr(opts.Stderr)

	if err := root.ExecuteContext(ctx); err != nil {
		// Nothing useful can be done if writing to stderr fails.
		_, _ = fmt.Fprintf(opts.Stderr, "error: %v\nRun 'podtalk --help' for usage.\n", err)
		// Until operations exist, every error is a usage error.
		return exitUsage
	}
	return exitOK
}
