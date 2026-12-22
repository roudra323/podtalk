package cli

import (
	"errors"
	"fmt"
	"testing"

	"github.com/roudra323/podtalk/internal/perr"
)

func TestExitCode(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want int
	}{
		{"no error", nil, 0},
		{"error without a code", errors.New("disk full"), 1},
		{"wrapped error keeps its code", fmt.Errorf("scan: %w", &perr.Error{Code: perr.CodeTimeout}), 6},
		{"unknown code", &perr.Error{Code: "SOMETHING_NEW"}, 1},

		{"operation failed", &perr.Error{Code: perr.CodeOperationFailed}, 1},
		{"invalid input", &perr.Error{Code: perr.CodeInvalidInput}, 2},
		{"invalid config", &perr.Error{Code: perr.CodeInvalidConfig}, 2},
		{"operation blocked", &perr.Error{Code: perr.CodeOperationBlocked}, 3},
		{"approval denied", &perr.Error{Code: perr.CodeApprovalDenied}, 3},
		{"approval unavailable", &perr.Error{Code: perr.CodeApprovalUnavailable}, 3},
		{"cluster unreachable", &perr.Error{Code: perr.CodeClusterUnreachable}, 4},
		{"docker unreachable", &perr.Error{Code: perr.CodeDockerUnreachable}, 4},
		{"provider error", &perr.Error{Code: perr.CodeProviderError}, 5},
		{"timeout", &perr.Error{Code: perr.CodeTimeout}, 6},
		{"audit write failed", &perr.Error{Code: perr.CodeAuditWriteFailed}, 7},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := exitCode(tc.err); got != tc.want {
				t.Errorf("exitCode(%v) = %d, want %d", tc.err, got, tc.want)
			}
		})
	}
}
