package docker

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

const (
	defaultOperationTimeout = 12 * time.Second
	maxLogLines             = "100"
)

// Inspect returns a concise, read-only summary of a container.
func (c *Client) Inspect(ctx context.Context, containerID string) (string, error) {
	if c == nil || c.Binary == "" {
		return "", fmt.Errorf("Docker client is not configured")
	}
	containerID = strings.TrimSpace(containerID)
	if containerID == "" {
		return "", fmt.Errorf("select a container before inspecting it")
	}

	timeout := c.Timeout
	if timeout <= 0 {
		timeout = defaultOperationTimeout
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	format := "{{.Id}}\n{{.Name}}\n{{.Config.Image}}\n{{.State.Status}}\n{{.State.StartedAt}}\n{{.HostConfig.RestartPolicy.Name}}\n{{range $name, $_ := .NetworkSettings.Networks}}{{$name}} {{end}}"
	out, err := exec.CommandContext(ctx, c.Binary, "inspect", "--format", format, containerID).Output()
	if err != nil {
		return "", fmt.Errorf("could not inspect container %q: %w", containerID, err)
	}
	return strings.TrimSpace(string(out)), nil
}

// Logs returns the most recent 100 timestamped log lines for a container.
func (c *Client) Logs(ctx context.Context, containerID string) (string, error) {
	if c == nil || c.Binary == "" {
		return "", fmt.Errorf("Docker client is not configured")
	}
	containerID = strings.TrimSpace(containerID)
	if containerID == "" {
		return "", fmt.Errorf("select a container before viewing logs")
	}

	timeout := c.Timeout
	if timeout <= 0 {
		timeout = defaultOperationTimeout
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	out, err := exec.CommandContext(ctx, c.Binary, "logs", "--tail", maxLogLines, "--timestamps", containerID).CombinedOutput()
	if err != nil {
		detail := strings.TrimSpace(string(out))
		if detail != "" {
			return "", fmt.Errorf("could not read logs for %q: %s", containerID, detail)
		}
		return "", fmt.Errorf("could not read logs for %q: %w", containerID, err)
	}
	logs := strings.TrimSpace(string(out))
	if logs == "" {
		return "No log output is available for this container.", nil
	}
	return logs, nil
}
