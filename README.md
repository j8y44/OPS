# OpsPilot

OpsPilot is a local-first DevOps control center that brings infrastructure visibility and project discovery into a single terminal interface.

The application is built with Go and provides an interactive terminal dashboard powered by Bubble Tea. Docker integration uses the Docker CLI and the active Docker context.

## Features

- Interactive terminal dashboard with responsive layouts and keyboard navigation.
- Workspace discovery for Go, Rust, JavaScript/TypeScript, Python, Java, Ruby and PHP projects.
- Rust project metadata detection from `Cargo.toml`, including package name and version.
- Docker daemon connectivity and server-version detection.
- Discovery of running and stopped containers.
- Read-only container inspection.
- Timestamped container log viewing, limited to the most recent 100 lines.
- Manual refresh of container information.
- Clear connection and command error states.
- No Docker credentials are requested or stored.

## Requirements

- Go 1.26 or later.
- Docker Desktop on Windows or macOS, or Docker Engine on Linux.
- Docker CLI available on your system PATH.
- A terminal that supports ANSI styling and interactive keyboard input.

Docker features require an accessible Docker daemon and a valid active Docker context. Workspace scanning uses the local filesystem and does not require Docker.

## Installation

Clone the repository and enter the project directory:

```bash
git clone https://github.com/j8y44/OPS.git
cd OPS
```

Run the application directly:

```bash
go run ./cmd/opspilot
```

Build a standalone executable:

**Windows (PowerShell)**

```powershell
go build -o opspilot.exe ./cmd/opspilot
.\\opspilot.exe
```

**Linux / macOS**

```bash
go build -o opspilot ./cmd/opspilot
./opspilot
```

## Usage

Launch the dashboard:

```bash
go run ./cmd/opspilot
```

Scan the current workspace for supported project manifests:

```bash
go run ./cmd/opspilot scan
```

Scan a specific directory:

```bash
go run ./cmd/opspilot scan ./services
```

Display project information:

```bash
go run ./cmd/opspilot about
```

Display the application version:

```bash
go run ./cmd/opspilot --version
```

### Workspace discovery

OpsPilot recognises projects through their standard manifest files:

| Language | Manifest |
|---|---|
| Rust | `Cargo.toml` |
| Go | `go.mod` |
| JavaScript / TypeScript | `package.json` |
| Python | `pyproject.toml`, `requirements.txt` |
| Java | `pom.xml`, `build.gradle`, `build.gradle.kts` |
| Ruby | `Gemfile` |
| PHP | `composer.json` |

Generated and dependency directories such as `.git`, `target`, `node_modules`, `vendor`, `dist` and `build` are excluded from scans.

### Keyboard controls

| Key | Action |
|---|---|
| Arrow keys or H/J/K/L | Navigate the workspace |
| Tab / Shift+Tab | Move between sections |
| Home / End | Select the first or last section |
| Enter | Open the selected section |
| 1–6 | Open a section directly |
| J / K (Docker) | Select a container |
| I (Docker) | Inspect the selected container |
| G (Docker) | View the latest 100 log lines |
| R (Docker) | Refresh container discovery |
| Esc | Close details or return to Overview |
| ? | Toggle keyboard help |
| Q / Ctrl+C | Quit |

## Docker access and safety

OpsPilot communicates with Docker through the installed Docker CLI. It respects the active Docker context and the permissions of the current user.

The Docker integration currently performs read-only operations:

- `docker version`
- `docker ps --all`
- `docker inspect`
- `docker logs`

OpsPilot does not start, stop, restart, remove, create, or modify containers. Access to Docker is governed by the permissions configured on the host.

## Development

Download dependencies:

```bash
go mod download
```

Run the test suite:

```bash
go test -race -mod=readonly ./...
```

Run static analysis:

```bash
go vet ./...
```

Build the application:

```bash
go build ./cmd/opspilot
```

## Project structure

```text
cmd/opspilot/       Application entry point
internal/cli/       Command-line interface
internal/docker/    Docker client and container operations
internal/project/  Workspace and language discovery
internal/tui/       Terminal dashboard and interaction
docs/               Project documentation
.github/workflows/  Continuous integration
```

## Contributing

Contributions are welcome. Please open an issue to discuss substantial changes before submitting a pull request. Keep changes focused, include tests for new behavior, and ensure the test suite, static analysis, and build complete successfully.

## License

See the LICENSE file for license terms.
