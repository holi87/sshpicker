package cli

import "github.com/spf13/cobra"

func newFavoriteCmd(deps dependencies, configOverride *string) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "favorite",
		Short: "Manage favorite SSH hosts",
	}

	cmd.AddCommand(&cobra.Command{
		Use:   "add <alias>",
		Short: "Mark a host as favorite",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			configPath, err := deps.resolver.Resolve(*configOverride)
			if err != nil {
				return err
			}
			if err := ensureAliasExists(deps, configPath, args[0]); err != nil {
				return err
			}

			return deps.metadataStore.AddFavorite(args[0])
		},
	})

	cmd.AddCommand(&cobra.Command{
		Use:   "remove <alias>",
		Short: "Remove a host from favorites",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return deps.metadataStore.RemoveFavorite(args[0])
		},
	})

	cmd.AddCommand(&cobra.Command{
		Use:   "list",
		Short: "List favorite hosts",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			favorites, err := deps.metadataStore.Favorites()
			if err != nil {
				return err
			}

			return deps.listPrinter.PrintAliases(deps.stdout, favorites)
		},
	})

	return cmd
}
