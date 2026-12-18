package project

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestDiscoverFindsRustAndGoProjects(t *testing.T) {
	root := t.TempDir()
	rustDir := filepath.Join(root, "rust-service")
	goDir := filepath.Join(root, "go-service")
	if err := os.MkdirAll(rustDir, 0o755); err != nil { t.Fatal(err) }
	if err := os.MkdirAll(goDir, 0o755); err != nil { t.Fatal(err) }
	if err := os.WriteFile(filepath.Join(rustDir, "Cargo.toml"), []byte("[package]\nname = \"api\"\nversion = \"0.4.1\"\n"), 0o600); err != nil { t.Fatal(err) }
	if err := os.WriteFile(filepath.Join(goDir, "go.mod"), []byte("module example.com/api\n"), 0o600); err != nil { t.Fatal(err) }

	projects, err := Discover(root)
	if err != nil { t.Fatal(err) }
	if len(projects) != 2 { t.Fatalf("got %d projects, want 2: %#v", len(projects), projects) }

	var rust Project
	for _, item := range projects {
		if item.Path == "rust-service" { rust = item }
	}
	if !reflect.DeepEqual(rust.Languages, []string{"Rust"}) { t.Fatalf("Rust languages = %#v", rust.Languages) }
	if rust.Manifest != "Cargo.toml" || rust.PackageName != "api" || rust.PackageVersion != "0.4.1" {
		t.Fatalf("unexpected Cargo metadata: %#v", rust)
	}
}

func TestDiscoverSkipsBuildDirectories(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "target", "generated")
	if err := os.MkdirAll(target, 0o755); err != nil { t.Fatal(err) }
	if err := os.WriteFile(filepath.Join(target, "Cargo.toml"), []byte("[package]\nname = \"generated\"\n"), 0o600); err != nil { t.Fatal(err) }
	projects, err := Discover(root)
	if err != nil { t.Fatal(err) }
	if len(projects) != 0 { t.Fatalf("expected generated project to be ignored, got %#v", projects) }
}

func TestDiscoverRejectsFilePath(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "not-a-directory")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil { t.Fatal(err) }
	if _, err := Discover(file); err == nil { t.Fatal("expected a non-directory path error") }
}
