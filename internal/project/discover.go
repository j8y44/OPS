package project

import (
	"bufio"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

type Project struct {
	Path           string
	Languages      []string
	Manifest       string
	PackageName    string
	PackageVersion string
}

// Discover scans a workspace for supported project manifests. Build output and
// dependency directories are skipped so generated files are not treated as projects.
func Discover(root string) ([]Project, error) {
	absolute, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("resolve workspace path: %w", err)
	}
	info, err := os.Stat(absolute)
	if err != nil {
		return nil, fmt.Errorf("access workspace: %w", err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("workspace path is not a directory: %s", absolute)
	}

	var projects []Project
	err = filepath.WalkDir(absolute, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() && path != absolute && ignoredDirectory(entry.Name()) {
			return filepath.SkipDir
		}
		if entry.IsDir() {
			return nil
		}

		name := entry.Name()
		parent := filepath.Dir(path)
		project := findProject(projects, relativePath(absolute, parent))
		if project == nil {
			projects = append(projects, Project{Path: relativePath(absolute, parent)})
			project = &projects[len(projects)-1]
		}
		switch name {
		case "Cargo.toml":
			addLanguage(project, "Rust")
			project.Manifest = appendManifest(project.Manifest, name)
			project.PackageName, project.PackageVersion = cargoPackage(path)
		case "go.mod":
			addLanguage(project, "Go")
			project.Manifest = appendManifest(project.Manifest, name)
		case "package.json":
			addLanguage(project, "JavaScript/TypeScript")
			project.Manifest = appendManifest(project.Manifest, name)
		case "pyproject.toml", "requirements.txt":
			addLanguage(project, "Python")
			project.Manifest = appendManifest(project.Manifest, name)
		case "pom.xml", "build.gradle", "build.gradle.kts":
			addLanguage(project, "Java")
			project.Manifest = appendManifest(project.Manifest, name)
		case "Gemfile":
			addLanguage(project, "Ruby")
			project.Manifest = appendManifest(project.Manifest, name)
		case "composer.json":
			addLanguage(project, "PHP")
			project.Manifest = appendManifest(project.Manifest, name)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("scan workspace: %w", err)
	}

	filtered := projects[:0]
	for _, item := range projects {
		if len(item.Languages) > 0 {
			filtered = append(filtered, item)
		}
	}
	return filtered, nil
}

func ignoredDirectory(name string) bool {
	switch name {
	case ".git", ".idea", ".vscode", "node_modules", "target", "vendor", "dist", "build":
		return true
	default:
		return false
	}
}

func findProject(projects []Project, path string) *Project {
	for i := range projects {
		if filepath.Clean(projects[i].Path) == filepath.Clean(path) {
			return &projects[i]
		}
	}
	return nil
}

func relativePath(root, path string) string {
	rel, err := filepath.Rel(root, path)
	if err != nil || rel == "." {
		return "."
	}
	return filepath.ToSlash(rel)
}

func addLanguage(project *Project, language string) {
	for _, existing := range project.Languages {
		if existing == language {
			return
		}
	}
	project.Languages = append(project.Languages, language)
}

func appendManifest(current, name string) string {
	if current == "" {
		return name
	}
	return current + ", " + name
}

func cargoPackage(path string) (string, string) {
	file, err := os.Open(path)
	if err != nil {
		return "", ""
	}
	defer file.Close()

	var name, version string
	inPackage := false
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			inPackage = line == "[package]"
			continue
		}
		if !inPackage {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		value = strings.Trim(strings.TrimSpace(value), "\"" + "'")
		switch strings.TrimSpace(key) {
		case "name":
			name = value
		case "version":
			version = value
		}
	}
	return name, version
}
