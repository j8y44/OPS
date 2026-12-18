package tui

import "github.com/j8y44/OPS/internal/docker"

type dockerResultMsg struct {
	snapshot docker.Snapshot
	err      error
}

type dockerActionResultMsg struct {
	action string
	output string
	err    error
}
