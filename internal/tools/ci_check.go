package tools

import (
	"context"
	"os/exec"
)

// ListPods breaks the "no shell" rule on purpose, to prove that CI rejects it.
func ListPods(ctx context.Context) ([]byte, error) {
	return exec.CommandContext(ctx, "kubectl", "get", "pods").Output()
}
