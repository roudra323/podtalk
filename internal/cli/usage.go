package cli

import (
	"github.com/spf13/cobra"

	"github.com/roudra323/podtalk/internal/perr"
)

// usageError marks a mistake in how the command was typed. Cobra's own errors
// carry no code, so without this they would look like failed operations.
func usageError(cmd *cobra.Command, err error) error {
	return &perr.Error{
		Code: perr.CodeInvalidInput,
		Msg:  err.Error(),
		Hint: "Run '" + cmd.CommandPath() + " --help' for usage.",
	}
}

// noArgs rejects arguments, like cobra.NoArgs, with a usage error.
func noArgs(cmd *cobra.Command, args []string) error {
	if err := cobra.NoArgs(cmd, args); err != nil {
		return usageError(cmd, err)
	}
	return nil
}
