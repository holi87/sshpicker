package cli

import "github.com/spf13/cobra"

func newRecentCmd(deps dependencies) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "recent",
		Short: "Inspect recent SSH hosts",
	}

	cmd.AddCommand(&cobra.Command{
		Use:   "list",
		Short: "List recently launched hosts",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			recents, err := deps.metadataStore.Recents()
			if err != nil {
				return err
			}

			return deps.listPrinter.PrintAliases(deps.stdout, recents)
		},
	})

	return cmd
}
