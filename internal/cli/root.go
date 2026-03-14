package cli

import (
	"context"
	"fmt"
	"os"

	"github.com/grzegorzholak/sshpick/internal/configpath"
	"github.com/grzegorzholak/sshpick/internal/launcher"
	"github.com/grzegorzholak/sshpick/internal/output"
	"github.com/grzegorzholak/sshpick/internal/selector"
	"github.com/grzegorzholak/sshpick/internal/sshconfig"
	"github.com/spf13/cobra"
)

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
	var opts options

	app := NewApp(
		configpath.New(),
		sshconfig.NewParser(),
		selector.NewPromptSelector(os.Stdin, os.Stdout),
		launcher.New(os.Stdin, os.Stdout, os.Stderr),
		output.NewPrinter(),
		os.Stdout,
	)

	cmd := &cobra.Command{
		Use:   "sshpick",
		Short: "Select an SSH host from your config and connect",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return app.Run(context.Background(), opts)
		},
	}

	cmd.Flags().StringVar(&opts.configPath, "config", "", "Override the SSH config path")
	cmd.Flags().BoolVar(&opts.dryRun, "dry-run", false, "Print the ssh command without launching it")
	cmd.Flags().BoolVar(&opts.printOnly, "print", false, "Print parsed hosts and exit")
	cmd.MarkFlagsMutuallyExclusive("dry-run", "print")

	return cmd
}
