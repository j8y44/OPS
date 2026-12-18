package docker

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

type Container struct {
	ID     string
	Name   string
	Image  string
	Status string
	Ports  string
}

type Snapshot struct {
	ServerVersion string
	Containers    []Container
}

type Client struct {
	Binary  string
	Timeout time.Duration
}

func New() (*Client, error) {
	binary, err := exec.LookPath("docker")
	if err != nil {
		return nil, fmt.Errorf("Docker CLI not found; install Docker Desktop and ensure docker is on PATH")
	}
	return &Client{Binary: binary, Timeout: 8 * time.Second}, nil
}

func (c *Client) Snapshot(ctx context.Context) (Snapshot, error) {
	if c == nil || c.Binary == "" {
		return Snapshot{}, fmt.Errorf("Docker client is not configured")
	}
	timeout := c.Timeout
	if timeout <= 0 {
		timeout = 8 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	versionCtx, versionCancel := context.WithTimeout(ctx, 4*time.Second)
	defer versionCancel()
	versionOut, err := exec.CommandContext(versionCtx, c.Binary, "version", "--format", "{{.Server.Version}}").Output()
	if err != nil {
		return Snapshot{}, fmt.Errorf("Docker daemon unavailable; start Docker Desktop and try again")
	}
	version := strings.TrimSpace(string(versionOut))
	if version == "" {
		return Snapshot{}, fmt.Errorf("Docker daemon returned an empty server version")
	}

	format := "{{.ID}}\t{{.Names}}\t{{.Image}}\t{{.Status}}\t{{.Ports}}"
	out, err := exec.CommandContext(ctx, c.Binary, "ps", "--all", "--format", format).Output()
	if err != nil {
		return Snapshot{}, fmt.Errorf("could not list containers: %w", err)
	}
	containers, err := ParseContainers(string(out))
	if err != nil {
		return Snapshot{}, err
	}
	return Snapshot{ServerVersion: version, Containers: containers}, nil
}

func ParseContainers(output string) ([]Container, error) {
	var containers []Container
	// Preserve trailing tab characters: Docker emits an empty final Ports field
	// for containers without published ports.
	output = strings.TrimRight(output, "\r\n")
	for lineNo, line := range strings.Split(output, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		fields := strings.Split(line, "\t")
		if len(fields) != 5 {
			return nil, fmt.Errorf("invalid Docker container row %d: expected 5 fields, got %d", lineNo+1, len(fields))
		}
		containers = append(containers, Container{
			ID: strings.TrimSpace(fields[0]), Name: strings.TrimSpace(fields[1]),
			Image: strings.TrimSpace(fields[2]), Status: strings.TrimSpace(fields[3]),
			Ports: strings.TrimSpace(fields[4]),
		})
	}
	return containers, nil
}
