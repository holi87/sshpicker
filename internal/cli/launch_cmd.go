package cli

import (
	"context"
	"fmt"
	"io"

	"github.com/spf13/cobra"
)

func newLaunchCmd(deps dependencies, configOverride *string) *cobra.Command {
	var terminalApp bool

	cmd := &cobra.Command{
		Use:   "launch <alias>",
		Short: "Launch an SSH alias directly",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			configPath, err := deps.resolver.Resolve(*configOverride)
			if err != nil {
				return err
			}
			if err := ensureAliasExists(deps, configPath, args[0]); err != nil {
				return err
			}

			recordRecentWarning(deps.metadataStore, deps.stderr, args[0])
			if terminalApp {
				return deps.terminalAppSSH.Launch(context.Background(), args[0])
			}

			return deps.interactiveSSH.Launch(context.Background(), args[0])
		},
	}

	cmd.Flags().BoolVar(&terminalApp, "terminal-app", false, "Launch the selected alias in Terminal.app")

	return cmd
}

func ensureAliasExists(deps dependencies, configPath, alias string) error {
	ok, err := deps.catalog.HasAlias(configPath, alias)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("alias %q not found in %s", alias, configPath)
	}

	return nil
}

func recordRecentWarning(recorder recentRecorder, stderr io.Writer, alias string) {
	if recorder == nil {
		return
	}
	if err := recorder.RecordRecent(alias); err != nil && stderr != nil {
		_, _ = fmt.Fprintf(stderr, "warning: record recent host: %v\n", err)
	}
}
