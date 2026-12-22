// Command podtalk turns plain-English requests into safe Kubernetes and Docker
// operations.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/roudra323/podtalk/internal/cli"
)

// version is set at build time with -ldflags "-X main.version=v1.2.3".
var version = "dev"

func main() {
	os.Exit(run())
}

// run exists so that deferred calls finish before main calls os.Exit.
func run() int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	return cli.Run(ctx, cli.Options{
		Args:    os.Args[1:],
		Stdout:  os.Stdout,
		Stderr:  os.Stderr,
		Version: version,
	})
}
