# sshpick

`sshpick` is a macOS-focused SSH picker with a Go CLI core and a minimal native macOS wrapper. It reads SSH aliases from your OpenSSH config, keeps lightweight local metadata for favorites and recents, and launches the selected alias either in your current terminal or in Terminal.app.

The core keeps parsing, metadata, selection, output, and launching separate so the project stays easy to extend without turning into one large command handler.

## Features

- Parses `Host` entries from `~/.ssh/config`
- Supports OpenSSH `Include` directives with recursive loading
- Supports multiple aliases on a single `Host` line
- Ignores wildcard-only aliases such as `Host *`
- De-duplicates duplicate aliases after include expansion, keeping the first declaration
- Stores favorites and recent connections in a local metadata file
- Shows favorites first, then recent hosts, in the interactive picker and host listing
- Shows an interactive searchable selector in the terminal
- Supports `--config`, `--dry-run`, `--print`, `hosts --json`, `favorite`, `recent`, and `launch`
- Preserves terminal IO when launching `ssh`
- Includes a minimal SwiftUI macOS wrapper that calls the CLI backend

## Requirements

- macOS for the primary interactive experience
- Go 1.26 or newer for development

## Installation

Build the CLI from source:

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

The CLI stores local metadata in:

```text
~/Library/Application Support/sshpick/metadata.json
```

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

Print ordered hosts as JSON for scripting or GUI integrations:

```bash
./bin/sshpick hosts --json
```

Mark a host as favorite:

```bash
./bin/sshpick favorite add prod
```

List favorites and recent hosts:

```bash
./bin/sshpick favorite list
./bin/sshpick recent list
```

Launch an alias directly in Terminal.app:

```bash
./bin/sshpick launch --terminal-app prod
```

### Flags

- `--config`: override the SSH config path
- `--dry-run`: print the command that would be executed and exit
- `--print`: print parsed hosts in a table and exit

### Commands

- `sshpick hosts [--json]`
- `sshpick favorite add <alias>`
- `sshpick favorite remove <alias>`
- `sshpick favorite list`
- `sshpick recent list`
- `sshpick launch [--terminal-app] <alias>`

## Include support

`sshpick` resolves `Include` directives recursively and supports both relative and absolute include paths.

- Relative include paths are resolved from the directory of the including file.
- Globbed include paths are expanded in lexical order.
- Missing non-glob include files return an error.
- Duplicate aliases are de-duplicated after expansion, and the first declaration wins.

This keeps parsing deterministic without mixing file traversal into the host domain model.

## Metadata behavior

Favorites and recents are stored separately from parsed SSH host definitions.

- Favorites are explicitly managed with `favorite add` and `favorite remove`.
- Recent hosts are recorded automatically after a launch command or interactive selection.
- Ordered host lists show favorites first, then recent hosts, then the remaining aliases alphabetically.

This metadata layer does not modify `~/.ssh/config`.

## macOS wrapper

The SwiftUI wrapper is intentionally thin and uses the CLI as its backend:

- It reads hosts via `sshpick hosts --json`
- It launches selections via `sshpick launch --terminal-app <alias>`
- It relies on the installed CLI instead of duplicating parsing or launch logic

Build the wrapper:

```bash
make gui-build
```

Run it during development:

```bash
make gui-run
```

If the CLI is not on your `PATH`, point the wrapper to it explicitly:

```bash
SSHPICK_CLI_PATH=/full/path/to/sshpick make gui-run
```

If you want the wrapper to use a non-default SSH config, set:

```bash
SSHPICK_CONFIG_PATH=/full/path/to/ssh_config make gui-run
```

## Development

Available make targets:

- `make build`
- `make test`
- `make lint`
- `make run`
- `make install`
- `make gui-build`
- `make gui-run`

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
- `internal/catalog`: ordered host listing from parsed SSH config and local metadata
- `internal/configpath`: default and override path resolution
- `internal/metadata`: favorites and recents stored in a user-local file
- `internal/sshconfig`: SSH config parsing
- `internal/filter`: search and alias filtering helpers
- `internal/selector`: interactive host picker
- `internal/launcher`: `ssh` subprocess execution
- `internal/output`: printable host output for `--print`
- `internal/model`: simple domain model
- `macos/SSHPickApp`: thin SwiftUI wrapper around CLI commands

## CI and releases

GitHub Actions includes:

- `ci.yml` for Go tests, vet, build, and a macOS SwiftUI wrapper build
- `release.yml` for cross-platform tagged release artifacts

Tagged releases build:

- `darwin/arm64`
- `darwin/amd64`
- `linux/amd64`

The release workflow currently publishes CLI binaries. The SwiftUI wrapper is built in CI on macOS to catch regressions in the desktop layer.
