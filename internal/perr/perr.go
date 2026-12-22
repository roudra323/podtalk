package perr

// Code says what kind of failure happened. Front ends use it to choose an exit
// code or an HTTP status, so they never have to read the message.
type Code string

// Every error code Podtalk uses.
const (
	CodeInvalidInput        Code = "INVALID_INPUT"
	CodeInvalidConfig       Code = "INVALID_CONFIG"
	CodeOperationBlocked    Code = "OPERATION_BLOCKED"
	CodeApprovalDenied      Code = "APPROVAL_DENIED"
	CodeApprovalUnavailable Code = "APPROVAL_UNAVAILABLE" // no one can approve, for example no TTY
	CodeOperationFailed     Code = "OPERATION_FAILED"
	CodeClusterUnreachable  Code = "CLUSTER_UNREACHABLE"
	CodeDockerUnreachable   Code = "DOCKER_UNREACHABLE"
	CodeProviderError       Code = "PROVIDER_ERROR"
	CodeTimeout             Code = "TIMEOUT"
	CodeAuditWriteFailed    Code = "AUDIT_WRITE_FAILED"
)

// Error is a failure that Podtalk can explain to the user.
type Error struct {
	Code Code
	Msg  string // what went wrong, in lower case and without a final period
	Hint string // what the user can try next; may be empty
	Err  error  // the original error; may be nil
}

// Error returns the message, followed by the original error when there is one.
func (e *Error) Error() string {
	if e.Err == nil {
		return e.Msg
	}
	return e.Msg + ": " + e.Err.Error()
}

// Unwrap returns the original error, so errors.Is and errors.As can find it.
func (e *Error) Unwrap() error {
	return e.Err
}
