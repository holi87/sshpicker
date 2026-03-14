package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"

	"github.com/grzegorzholak/sshpick/internal/model"
)

type options struct {
	configPath string
	dryRun     bool
	printOnly  bool
}

type configResolver interface {
	Resolve(override string) (string, error)
}

type hostParser interface {
	ParseFile(path string) ([]model.Host, error)
}

type hostSelector interface {
	Select(hosts []model.Host) (*model.Host, bool, error)
}

type hostLauncher interface {
	Launch(ctx context.Context, alias string) error
}

type hostPrinter interface {
	PrintHosts(writer io.Writer, hosts []model.Host) error
}

type App struct {
	resolver configResolver
	parser   hostParser
	selector hostSelector
	launcher hostLauncher
	printer  hostPrinter
	stdout   io.Writer
}

func NewApp(
	resolver configResolver,
	parser hostParser,
	selector hostSelector,
	launcher hostLauncher,
	printer hostPrinter,
	stdout io.Writer,
) App {
	return App{
		resolver: resolver,
		parser:   parser,
		selector: selector,
		launcher: launcher,
		printer:  printer,
		stdout:   stdout,
	}
}

func (a App) Run(ctx context.Context, opts options) error {
	configPath, err := a.resolver.Resolve(opts.configPath)
	if err != nil {
		return err
	}

	hosts, err := a.parser.ParseFile(configPath)
	if err != nil {
		return err
	}

	if opts.printOnly {
		return a.printer.PrintHosts(a.stdout, hosts)
	}

	if len(hosts) == 0 {
		return fmt.Errorf("no selectable SSH hosts found in %s", configPath)
	}

	selected, ok, err := a.selector.Select(hosts)
	if err != nil {
		return fmt.Errorf("select host: %w", err)
	}
	if !ok || selected == nil {
		return nil
	}

	if opts.dryRun {
		_, err := fmt.Fprintln(a.stdout, "ssh", selected.Alias)
		return err
	}

	if err := a.launcher.Launch(ctx, selected.Alias); err != nil {
		return fmt.Errorf("launch ssh %s: %w", selected.Alias, err)
	}

	return nil
}

func exitCode(err error) int {
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) && exitErr.ProcessState != nil {
		return exitErr.ProcessState.ExitCode()
	}

	return 1
}
