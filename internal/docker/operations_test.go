package docker

import (
	"context"
	"testing"
)

func TestContainerOperationsRejectInvalidClient(t *testing.T) {
	var client *Client
	if _, err := client.Inspect(context.Background(), "abc"); err == nil {
		t.Fatal("Inspect should reject a nil client")
	}
	if _, err := client.Logs(context.Background(), "abc"); err == nil {
		t.Fatal("Logs should reject a nil client")
	}
	client = &Client{}
	if _, err := client.Inspect(context.Background(), "abc"); err == nil {
		t.Fatal("Inspect should reject an unconfigured client")
	}
	if _, err := client.Logs(context.Background(), "abc"); err == nil {
		t.Fatal("Logs should reject an unconfigured client")
	}
}

func TestContainerOperationsRequireContainerID(t *testing.T) {
	client := &Client{Binary: "docker"}
	if _, err := client.Inspect(context.Background(), "  "); err == nil {
		t.Fatal("Inspect should require a container ID")
	}
	if _, err := client.Logs(context.Background(), "  "); err == nil {
		t.Fatal("Logs should require a container ID")
	}
}
