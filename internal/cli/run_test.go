package cli_test

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/roudra323/podtalk/internal/cli"
)

func TestRun(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantCode   int
		wantStdout string // text stdout must contain; empty means stdout stays empty
		wantStderr string // text stderr must contain; empty means stderr stays empty
	}{
		{
			name:       "version command prints the version to stdout",
			args:       []string{"version"},
			wantStdout: "podtalk v1.2.3 (go",
		},
		{
			name:       "version flag prints the version to stdout",
			args:       []string{"--version"},
			wantStdout: "v1.2.3",
		},
		{
			name:       "-v is not a shortcut for the version flag",
			args:       []string{"-v"},
			wantCode:   2,
			wantStderr: "unknown shorthand flag: 'v'",
		},
		{
			name:       "no arguments prints help",
			args:       []string{},
			wantStdout: "Usage:",
		},
		{
			name:       "unknown command is a usage error on stderr",
			args:       []string{"no-such-command"},
			wantCode:   2,
			wantStderr: "Run 'podtalk --help' for usage.",
		},
		{
			name:       "unknown flag is a usage error on stderr",
			args:       []string{"version", "--no-such-flag"},
			wantCode:   2,
			wantStderr: "unknown flag: --no-such-flag",
		},
		{
			name:       "usage hint names the command that was typed",
			args:       []string{"version", "extra"},
			wantCode:   2,
			wantStderr: "Run 'podtalk version --help' for usage.",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer

			code := cli.Run(t.Context(), cli.Options{
				Args:    tc.args,
				Stdout:  &stdout,
				Stderr:  &stderr,
				Version: "v1.2.3",
			})

			if code != tc.wantCode {
				t.Errorf("Run() = %d, want %d", code, tc.wantCode)
			}
			checkOutput(t, "stdout", stdout.String(), tc.wantStdout)
			checkOutput(t, "stderr", stderr.String(), tc.wantStderr)
		})
	}
}

// brokenWriter fails every write, like a full disk or a closed pipe.
type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) {
	return 0, errors.New("disk full")
}

func TestRunReportsAFailureThatIsNotAUsageError(t *testing.T) {
	var stderr bytes.Buffer

	code := cli.Run(t.Context(), cli.Options{
		Args:   []string{"version"},
		Stdout: brokenWriter{},
		Stderr: &stderr,
	})

	if code != 1 {
		t.Errorf("Run() = %d, want 1", code)
	}
	if got, want := stderr.String(), "error: print version: disk full\n"; got != want {
		t.Errorf("stderr = %q, want %q", got, want)
	}
}

// checkOutput fails the test unless got contains want, or is empty when want is.
func checkOutput(t *testing.T, stream, got, want string) {
	t.Helper()
	if want == "" && got != "" {
		t.Errorf("%s = %q, want it empty", stream, got)
	}
	if !strings.Contains(got, want) {
		t.Errorf("%s = %q, want it to contain %q", stream, got, want)
	}
}
