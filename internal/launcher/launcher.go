package launcher

import (
	"context"
	"io"
	"os/exec"
)

type Launcher struct {
	binary string
	stdin  io.Reader
	stdout io.Writer
	stderr io.Writer
}

func New(stdin io.Reader, stdout, stderr io.Writer) Launcher {
	return Launcher{
		binary: "ssh",
		stdin:  stdin,
		stdout: stdout,
		stderr: stderr,
	}
}

func (l Launcher) Build(alias string) *exec.Cmd {
	cmd := exec.Command(l.binary, alias)
	l.attach(cmd)
	return cmd
}

func (l Launcher) Launch(ctx context.Context, alias string) error {
	cmd := exec.CommandContext(ctx, l.binary, alias)
	l.attach(cmd)
	return cmd.Run()
}

func (l Launcher) attach(cmd *exec.Cmd) {
	cmd.Stdin = l.stdin
	cmd.Stdout = l.stdout
	cmd.Stderr = l.stderr
}
