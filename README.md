# OPS — OpsPilot

A local-first DevOps terminal control center written in Go.

## Progress: Day 3

OpsPilot now discovers local Docker containers from the terminal dashboard.
Open **Docker** to check the daemon, display the server version and list all
containers (running and stopped). Press **R** to refresh.

Docker integration uses the installed Docker CLI and the current Docker context.
All operations are read-only: OpsPilot does not start, stop, remove or modify
containers. No Docker credentials are requested or stored.

### Prerequisites

Go 1.26+, a modern terminal, and Docker Desktop (Windows/macOS) or Docker Engine
(Linux). Ensure the `docker` CLI is on PATH and the daemon is running.
Windows Terminal is recommended. Allow at least 40 columns by 16 rows;
120 by 32 or larger gives the full sidebar and card layout.

### Run on Windows

```powershell
git clone https://github.com/j8y44/OPS.git
cd OPS
go mod download
go run ./cmd/opspilot
```

### Keyboard controls

| Key | Action |
|---|---|
| Arrows or h/j/k/l | Move the section cursor |
| Tab / Shift+Tab | Cycle forward / backward |
| Home / End | Move to first / last section |
| Enter | Open the highlighted section |
| 1–6 | Open section directly |
| R | Refresh Docker container discovery |
| Esc | Return to Overview; close help when help is open |
| ? | Toggle keyboard help |
| Q / Ctrl+C | Quit |

### Commands and checks

```powershell
go run ./cmd/opspilot about
go run ./cmd/opspilot --version
go test -race -mod=readonly ./...
go vet ./...
go build -o opspilot.exe ./cmd/opspilot
.\opspilot.exe
```

See [the 8-day roadmap](docs/ROADMAP.md). Next: Docker logs and container
inspection on Day 4.
