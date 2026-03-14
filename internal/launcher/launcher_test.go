package launcher

import (
	"bytes"
	"strings"
	"testing"
)

func TestBuildCreatesSSHCommand(t *testing.T) {
	t.Parallel()

	stdin := strings.NewReader("")
	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}

	launcher := New(stdin, stdout, stderr)
	cmd := launcher.Build("prod")

	if len(cmd.Args) != 2 {
		t.Fatalf("len(cmd.Args) = %d, want 2", len(cmd.Args))
	}
	if cmd.Args[0] != "ssh" || cmd.Args[1] != "prod" {
		t.Fatalf("cmd.Args = %#v, want [ssh prod]", cmd.Args)
	}
	if cmd.Stdin != stdin {
		t.Fatal("expected stdin to be attached")
	}
	if cmd.Stdout != stdout {
		t.Fatal("expected stdout to be attached")
	}
	if cmd.Stderr != stderr {
		t.Fatal("expected stderr to be attached")
	}
}

func TestTerminalAppBuildCreatesOsaScriptCommand(t *testing.T) {
	t.Parallel()

	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}

	launcher := NewTerminalApp(stdout, stderr)
	cmd := launcher.Build("prod")

	if len(cmd.Args) != 3 {
		t.Fatalf("len(cmd.Args) = %d, want 3", len(cmd.Args))
	}
	if cmd.Args[0] != "osascript" || cmd.Args[1] != "-e" {
		t.Fatalf("cmd.Args = %#v, want osascript -e ...", cmd.Args)
	}
	if !strings.Contains(cmd.Args[2], "ssh 'prod'") {
		t.Fatalf("script = %q, want ssh command for alias", cmd.Args[2])
	}
	if cmd.Stdout != stdout {
		t.Fatal("expected stdout to be attached")
	}
	if cmd.Stderr != stderr {
		t.Fatal("expected stderr to be attached")
	}
}
