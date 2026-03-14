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
