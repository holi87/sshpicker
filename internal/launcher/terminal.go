package launcher

import (
	"context"
	"io"
	"os/exec"
	"strings"
)

type TerminalAppLauncher struct {
	binary string
	stdout io.Writer
	stderr io.Writer
}

func NewTerminalApp(stdout, stderr io.Writer) TerminalAppLauncher {
	return TerminalAppLauncher{
		binary: "osascript",
		stdout: stdout,
		stderr: stderr,
	}
}

func (l TerminalAppLauncher) Build(alias string) *exec.Cmd {
	cmd := exec.Command(l.binary, "-e", terminalScript(alias))
	l.attach(cmd)
	return cmd
}

func (l TerminalAppLauncher) Launch(ctx context.Context, alias string) error {
	cmd := exec.CommandContext(ctx, l.binary, "-e", terminalScript(alias))
	l.attach(cmd)
	return cmd.Run()
}

func (l TerminalAppLauncher) attach(cmd *exec.Cmd) {
	cmd.Stdout = l.stdout
	cmd.Stderr = l.stderr
}

func terminalScript(alias string) string {
	command := "ssh " + shellQuote(alias)

	return strings.Join([]string{
		`tell application "Terminal"`,
		`activate`,
		`if not (exists window 1) then reopen`,
		`do script "` + escapeAppleScript(command) + `" in front window`,
		`end tell`,
	}, "\n")
}

func shellQuote(value string) string {
	if value == "" {
		return "''"
	}

	return "'" + strings.ReplaceAll(value, "'", "'\"'\"'") + "'"
}

func escapeAppleScript(value string) string {
	value = strings.ReplaceAll(value, `\`, `\\`)
	return strings.ReplaceAll(value, `"`, `\"`)
}
