package cli

import (
	"bytes"
	"context"
	"io"
	"testing"

	"github.com/holi87/sshpicker/internal/model"
)

func TestAppRunPrintOnlyWritesParsedHosts(t *testing.T) {
	t.Parallel()

	stdout := &bytes.Buffer{}
	app := NewApp(
		stubResolver{path: "/tmp/config"},
		stubLister{hosts: []model.Host{{Alias: "prod", HostName: "prod.example.com"}}},
		stubSelector{},
		&stubLauncher{},
		stubPrinter{},
		stdout,
		&bytes.Buffer{},
		stubRecents{},
	)

	err := app.Run(context.Background(), options{printOnly: true})
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	if stdout.Len() == 0 {
		t.Fatal("expected print output")
	}
}

func TestAppRunDryRunPrintsSSHCommandWithoutLaunching(t *testing.T) {
	t.Parallel()

	stdout := &bytes.Buffer{}
	launcher := &stubLauncher{}
	app := NewApp(
		stubResolver{path: "/tmp/config"},
		stubLister{hosts: []model.Host{{Alias: "prod"}}},
		stubSelector{selected: &model.Host{Alias: "prod"}, ok: true},
		launcher,
		stubPrinter{},
		stdout,
		&bytes.Buffer{},
		stubRecents{},
	)

	err := app.Run(context.Background(), options{dryRun: true})
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	if got := stdout.String(); got != "ssh prod\n" {
		t.Fatalf("stdout = %q, want %q", got, "ssh prod\n")
	}
	if launcher.called {
		t.Fatal("launcher should not be called during dry-run")
	}
}

type stubResolver struct {
	path string
	err  error
}

func (s stubResolver) Resolve(string) (string, error) {
	return s.path, s.err
}

type stubLister struct {
	hosts []model.Host
	err   error
}

func (s stubLister) List(string) ([]model.Host, error) {
	return s.hosts, s.err
}

type stubSelector struct {
	selected *model.Host
	ok       bool
	err      error
}

func (s stubSelector) Select([]model.Host) (*model.Host, bool, error) {
	return s.selected, s.ok, s.err
}

type stubLauncher struct {
	called bool
	err    error
}

func (s *stubLauncher) Launch(context.Context, string) error {
	s.called = true
	return s.err
}

type stubPrinter struct{}

func (stubPrinter) PrintHosts(writer io.Writer, hosts []model.Host) error {
	_, err := writer.Write([]byte(hosts[0].Alias + "\n"))
	return err
}

type stubRecents struct {
	err error
}

func (s stubRecents) RecordRecent(string) error {
	return s.err
}
