package cli

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/roudra323/podtalk/internal/perr"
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

	err := root.ExecuteContext(ctx)
	if err != nil {
		printError(opts.Stderr, err)
	}
	return exitCode(err)
}

// printError shows err to the user, with its hint when it has one.
func printError(w io.Writer, err error) {
	// Nothing useful can be done if writing to stderr fails.
	_, _ = fmt.Fprintf(w, "error: %v\n", err)

	var podtalkErr *perr.Error
	if errors.As(err, &podtalkErr) && podtalkErr.Hint != "" {
		_, _ = fmt.Fprintln(w, podtalkErr.Hint)
	}
}
