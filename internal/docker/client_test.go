package docker

import "testing"

func TestParseContainers(t *testing.T) {
	got, err := ParseContainers("a1b2\tweb\tnginx:latest\tUp 2 hours\t0.0.0.0:8080->80/tcp\ncc33\tworker\tbusybox\tExited (0) 1 hour ago\t")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d containers, want 2", len(got))
	}
	if got[0].Name != "web" || got[0].Ports != "0.0.0.0:8080->80/tcp" {
		t.Fatalf("unexpected first container: %#v", got[0])
	}
	if got[1].Status != "Exited (0) 1 hour ago" {
		t.Fatalf("unexpected second container status: %q", got[1].Status)
	}
}

func TestParseContainersEmpty(t *testing.T) {
	got, err := ParseContainers("")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("got %d containers, want none", len(got))
	}
}

func TestParseContainersRejectsMalformedRow(t *testing.T) {
	if _, err := ParseContainers("id\tname\timage"); err == nil {
		t.Fatal("expected malformed row error")
	}
}
