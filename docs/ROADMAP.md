# OPS — 8-day sprint

| Day | Focus | Deliverable |
|---|---|---|
| 1 | Go module, Cobra CLI, Bubble Tea v2 dashboard, tests, CI | Launchable terminal foundation |
| 2 | Responsive TUI layout, sidebar and status cards | Polished terminal UI |
| 3 | Docker connection and container discovery | Live container status |
| 4 | Docker logs, inspection and refresh | Docker monitoring |
| 5 | GitHub Actions integration | Pipeline monitoring |
| 6 | Diagnostics rules and JSON output | opspilot doctor |
| 7 | Error handling, security and integration tests | Beta hardening |
| 8 | Documentation, release packaging | Installable beta candidate |

Days 1–3 are complete: the CLI foundation, responsive terminal UI and
read-only Docker discovery are implemented.

Day 3 detects the Docker CLI, verifies daemon connectivity, reads the server
version and lists running plus stopped containers in the dashboard. It uses
the user's active Docker context and performs no mutations. Docker logs and
container inspection are scheduled for Day 4.
