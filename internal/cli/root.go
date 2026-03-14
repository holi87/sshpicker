package cli

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/holi87/sshpicker/internal/catalog"
	"github.com/holi87/sshpicker/internal/configpath"
	"github.com/holi87/sshpicker/internal/launcher"
	"github.com/holi87/sshpicker/internal/metadata"
	"github.com/holi87/sshpicker/internal/output"
	"github.com/holi87/sshpicker/internal/selector"
	"github.com/holi87/sshpicker/internal/sshconfig"
	"github.com/spf13/cobra"
)

type dependencies struct {
	resolver       configResolver
	catalog        catalog.Service
	metadataStore  metadata.Store
	tablePrinter   output.Printer
	jsonPrinter    output.JSONPrinter
	listPrinter    output.ListPrinter
	stdin          io.Reader
	stdout         io.Writer
	stderr         io.Writer
	interactiveSSH launcher.Launcher
	terminalAppSSH launcher.TerminalAppLauncher
	interactiveApp App
}

func Execute() int {
	rootCmd := newRootCmd()
	rootCmd.SilenceUsage = true
	rootCmd.SilenceErrors = true

	if err := rootCmd.Execute(); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		return exitCode(err)
	}

	return 0
}

func newRootCmd() *cobra.Command {
	resolver := configpath.New()
	parser := sshconfig.NewParser()
	store := metadata.NewStore()
	catalogService := catalog.NewService(parser, store)

	deps := dependencies{
		resolver:       resolver,
		catalog:        catalogService,
		metadataStore:  store,
		tablePrinter:   output.NewPrinter(),
		jsonPrinter:    output.NewJSONPrinter(),
		listPrinter:    output.NewListPrinter(),
		stdin:          os.Stdin,
		stdout:         os.Stdout,
		stderr:         os.Stderr,
		interactiveSSH: launcher.New(os.Stdin, os.Stdout, os.Stderr),
		terminalAppSSH: launcher.NewTerminalApp(os.Stdout, os.Stderr),
	}
	deps.interactiveApp = NewApp(
		deps.resolver,
		deps.catalog,
		selector.NewPromptSelector(os.Stdin, os.Stdout),
		deps.interactiveSSH,
		deps.tablePrinter,
		deps.stdout,
		deps.stderr,
		deps.metadataStore,
	)

	var (
		configOverride string
		opts           options
	)

	cmd := &cobra.Command{
		Use:   "sshpick",
		Short: "Select an SSH host from your config and connect",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			opts.configPath = configOverride
			return deps.interactiveApp.Run(context.Background(), opts)
		},
	}

	cmd.PersistentFlags().StringVar(&configOverride, "config", "", "Override the SSH config path")
	cmd.Flags().BoolVar(&opts.dryRun, "dry-run", false, "Print the ssh command without launching it")
	cmd.Flags().BoolVar(&opts.printOnly, "print", false, "Print parsed hosts and exit")
	cmd.MarkFlagsMutuallyExclusive("dry-run", "print")

	cmd.AddCommand(newHostsCmd(deps, &configOverride))
	cmd.AddCommand(newFavoriteCmd(deps, &configOverride))
	cmd.AddCommand(newRecentCmd(deps))
	cmd.AddCommand(newLaunchCmd(deps, &configOverride))

	return cmd
}
