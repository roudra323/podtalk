package cli

import (
	"errors"

	"github.com/roudra323/podtalk/internal/perr"
)

// Exit codes returned by Run. The full table is in docs/coding-standards.md.
const (
	exitOK          = 0
	exitFailed      = 1
	exitUsage       = 2
	exitRefused     = 3
	exitUnreachable = 4
	exitProvider    = 5
	exitTimeout     = 6
	exitAudit       = 7
)

// exitCode returns the process exit code for err.
func exitCode(err error) int {
	if err == nil {
		return exitOK
	}
	var podtalkErr *perr.Error
	if !errors.As(err, &podtalkErr) {
		return exitFailed
	}
	switch podtalkErr.Code {
	case perr.CodeInvalidInput, perr.CodeInvalidConfig:
		return exitUsage
	case perr.CodeOperationBlocked, perr.CodeApprovalDenied, perr.CodeApprovalUnavailable:
		return exitRefused
	case perr.CodeClusterUnreachable, perr.CodeDockerUnreachable:
		return exitUnreachable
	case perr.CodeProviderError:
		return exitProvider
	case perr.CodeTimeout:
		return exitTimeout
	case perr.CodeAuditWriteFailed:
		return exitAudit
	case perr.CodeOperationFailed:
		return exitFailed
	default:
		return exitFailed
	}
}
