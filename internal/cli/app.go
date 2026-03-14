package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"

	"github.com/holi87/sshpicker/internal/model"
)

type options struct {
	configPath string
	dryRun     bool
	printOnly  bool
}

type configResolver interface {
	Resolve(override string) (string, error)
}

type hostLister interface {
	List(configPath string) ([]model.Host, error)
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

type recentRecorder interface {
	RecordRecent(alias string) error
}

type App struct {
	resolver configResolver
	lister   hostLister
	selector hostSelector
	launcher hostLauncher
	printer  hostPrinter
	stdout   io.Writer
	stderr   io.Writer
	recents  recentRecorder
}

func NewApp(
	resolver configResolver,
	lister hostLister,
	selector hostSelector,
	launcher hostLauncher,
	printer hostPrinter,
	stdout io.Writer,
	stderr io.Writer,
	recents recentRecorder,
) App {
	return App{
		resolver: resolver,
		lister:   lister,
		selector: selector,
		launcher: launcher,
		printer:  printer,
		stdout:   stdout,
		stderr:   stderr,
		recents:  recents,
	}
}

func (a App) Run(ctx context.Context, opts options) error {
	configPath, err := a.resolver.Resolve(opts.configPath)
	if err != nil {
		return err
	}

	hosts, err := a.lister.List(configPath)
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

	a.recordRecent(selected.Alias)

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

func (a App) recordRecent(alias string) {
	if a.recents == nil {
		return
	}
	if err := a.recents.RecordRecent(alias); err != nil && a.stderr != nil {
		_, _ = fmt.Fprintf(a.stderr, "warning: record recent host: %v\n", err)
	}
}
