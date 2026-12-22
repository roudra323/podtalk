package perr_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/roudra323/podtalk/internal/perr"
)

// errRefused stands in for an error from a library such as client-go.
var errRefused = errors.New("connection refused")

func TestErrorMessage(t *testing.T) {
	tests := []struct {
		name string
		err  *perr.Error
		want string
	}{
		{
			name: "shows only the message when there is no original error",
			err:  &perr.Error{Code: perr.CodeInvalidInput, Msg: "namespace is empty"},
			want: "namespace is empty",
		},
		{
			name: "adds the original error after the message",
			err:  &perr.Error{Code: perr.CodeClusterUnreachable, Msg: "connect to kind-podtalk", Err: errRefused},
			want: "connect to kind-podtalk: connection refused",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.err.Error(); got != tc.want {
				t.Errorf("Error() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestErrorIsFoundWhenWrapped(t *testing.T) {
	original := &perr.Error{Code: perr.CodeClusterUnreachable, Msg: "connect to kind-podtalk", Err: errRefused}
	wrapped := fmt.Errorf("scan the cluster: %w", original)

	var found *perr.Error
	if !errors.As(wrapped, &found) {
		t.Fatalf("errors.As(%v) = false, want true", wrapped)
	}
	if found.Code != perr.CodeClusterUnreachable {
		t.Errorf("Code = %q, want %q", found.Code, perr.CodeClusterUnreachable)
	}
	if !errors.Is(wrapped, errRefused) {
		t.Errorf("errors.Is(%v, errRefused) = false, want true", wrapped)
	}
}
