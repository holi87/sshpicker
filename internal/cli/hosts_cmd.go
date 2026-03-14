package cli

import "github.com/spf13/cobra"

func newHostsCmd(deps dependencies, configOverride *string) *cobra.Command {
	var jsonOutput bool

	cmd := &cobra.Command{
		Use:   "hosts",
		Short: "Print parsed SSH hosts",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			configPath, err := deps.resolver.Resolve(*configOverride)
			if err != nil {
				return err
			}

			hosts, err := deps.catalog.List(configPath)
			if err != nil {
				return err
			}

			if jsonOutput {
				return deps.jsonPrinter.PrintHosts(deps.stdout, hosts)
			}

			return deps.tablePrinter.PrintHosts(deps.stdout, hosts)
		},
	}

	cmd.Flags().BoolVar(&jsonOutput, "json", false, "Print hosts as JSON")

	return cmd
}
