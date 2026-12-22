package cli

import "github.com/spf13/cobra"

// newRootCommand builds the podtalk command and all of its subcommands.
func newRootCommand(version string) *cobra.Command {
	root := &cobra.Command{
		Use:   "podtalk",
		Short: "Talk to Kubernetes and Docker in plain English",
		Long: `Podtalk turns plain-English requests into Kubernetes and Docker operations,
checks that they are safe, and shows the equivalent kubectl or docker command.`,
		Example: "  podtalk version",
		Version: version,
		Args:    noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return cmd.Help()
		},
		// Run prints errors itself, so each error appears once.
		SilenceErrors: true,
		SilenceUsage:  true,
	}
	// Defined here because Cobra's own version flag would claim -v, which the
	// documentation reserves for --verbose.
	root.Flags().Bool("version", false, "print the Podtalk version")

	root.SetFlagErrorFunc(usageError)
	root.AddCommand(newVersionCommand(version))
	return root
}
