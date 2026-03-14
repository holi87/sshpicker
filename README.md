# sshpick

`sshpick` is a small macOS-focused CLI that reads SSH aliases from `~/.ssh/config`, lets you filter them interactively, and launches `ssh <alias>` for the selected entry.

The MVP keeps parsing, selection, output, and launching separate so the project stays easy to extend with features such as `Include` support, favorites, recents, or a GUI wrapper later.

## Features

- Parses `Host` entries from `~/.ssh/config`
- Supports multiple aliases on a single `Host` line
- Ignores wildcard-only aliases such as `Host *`
- Shows an interactive searchable selector in the terminal
- Supports `--config`, `--dry-run`, and `--print`
- Preserves terminal IO when launching `ssh`

## Requirements

- macOS for the primary interactive experience
- Go 1.26 or newer for development

## Installation

Build from source:

```bash
make build
```

The binary will be written to `bin/sshpick`.

Install into your system `PATH`:

```bash
make install
```

By default this copies the binary to `/usr/local/bin/sshpick`.

On Apple Silicon Macs using Homebrew, `/opt/homebrew/bin` is often the better target:

```bash
make install PREFIX=/opt/homebrew
```

If the target directory requires elevated privileges, run the install command with `sudo`.

## Usage

Launch the interactive picker using the default SSH config:

```bash
./bin/sshpick
```

Use a different SSH config file:

```bash
./bin/sshpick --config ~/work/ssh_config
```

Preview the SSH command without opening a session:

```bash
./bin/sshpick --dry-run
```

Print parsed hosts and exit:

```bash
./bin/sshpick --print
```

### Flags

- `--config`: override the SSH config path
- `--dry-run`: print the command that would be executed and exit
- `--print`: print parsed hosts in a table and exit

## Development

Available make targets:

- `make build`
- `make test`
- `make lint`
- `make run`
- `make install`

If Go is installed in a different location than `/opt/homebrew/bin/go`, override the variable:

```bash
make test GO=$(which go)
```

Examples:

```bash
make build
make install PREFIX=/opt/homebrew
make run
```

## Project layout

- `cmd/sshpick`: entrypoint only
- `internal/configpath`: default and override path resolution
- `internal/sshconfig`: SSH config parsing
- `internal/filter`: search and alias filtering helpers
- `internal/selector`: interactive host picker
- `internal/launcher`: `ssh` subprocess execution
- `internal/output`: printable host output for `--print`
- `internal/model`: simple domain model

## CI and releases

GitHub Actions includes:

- `ci.yml` for tests, vet, and build on pushes and pull requests
- `release.yml` for cross-platform tagged release artifacts

Tagged releases build:

- `darwin/arm64`
- `darwin/amd64`
- `linux/amd64`
