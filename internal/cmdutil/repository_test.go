package cmdutil

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeDefaultWorkspace(t *testing.T, workspace string) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("BB_CONFIG_DIR", dir)
	if workspace != "" {
		if err := os.WriteFile(filepath.Join(dir, "config.yml"), []byte("default_workspace: "+workspace+"\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestParseRepositoryUsesDefaultWorkspaceForBareRepoName(t *testing.T) {
	writeDefaultWorkspace(t, "hudle")

	workspace, repo, err := ParseRepository("laravel-12")
	if err != nil {
		t.Fatalf("ParseRepository(%q) returned error: %v", "laravel-12", err)
	}
	if workspace != "hudle" || repo != "laravel-12" {
		t.Errorf("ParseRepository(%q) = (%q, %q), want (%q, %q)", "laravel-12", workspace, repo, "hudle", "laravel-12")
	}
}

func TestParseRepositoryBareRepoNameWithoutDefaultWorkspace(t *testing.T) {
	writeDefaultWorkspace(t, "")

	_, _, err := ParseRepository("laravel-12")
	if err == nil {
		t.Fatalf("ParseRepository(%q) succeeded, want an error when no default workspace is set", "laravel-12")
	}
	if !strings.Contains(err.Error(), "invalid repository format") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestParseRepositoryExplicitWorkspaceWinsOverDefault(t *testing.T) {
	writeDefaultWorkspace(t, "hudle")

	workspace, repo, err := ParseRepository("other/laravel-12")
	if err != nil {
		t.Fatalf("ParseRepository returned error: %v", err)
	}
	if workspace != "other" || repo != "laravel-12" {
		t.Errorf("got (%q, %q), want (%q, %q)", workspace, repo, "other", "laravel-12")
	}
}
