package model

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestExtractFirstConflictFile(t *testing.T) {
	prompt := `Resolve conflicts.

--- FILE: conflict.txt ---
<<<<<<< HEAD
left
=======
right
>>>>>>> topic

Output format:
...`

	path, content, ok := extractFirstConflictFile(prompt)
	if !ok {
		t.Fatalf("expected conflict file to be parsed")
	}
	if path != "conflict.txt" {
		t.Fatalf("expected path conflict.txt, got %q", path)
	}
	if !strings.Contains(content, "<<<<<<< HEAD") {
		t.Fatalf("expected conflict markers in content")
	}
}

func TestResolveConflictMarkers(t *testing.T) {
	content := "<<<<<<< HEAD\nleft\n=======\nright\n>>>>>>> topic\n"

	ours, changed := resolveConflictMarkers(content, "ours")
	if !changed {
		t.Fatalf("expected changed=true for ours")
	}
	if strings.TrimSpace(ours) != "left" {
		t.Fatalf("expected ours resolution, got %q", ours)
	}

	theirs, changed := resolveConflictMarkers(content, "theirs")
	if !changed {
		t.Fatalf("expected changed=true for theirs")
	}
	if strings.TrimSpace(theirs) != "right" {
		t.Fatalf("expected theirs resolution, got %q", theirs)
	}
}

func TestBuildFullFilePatchApplies(t *testing.T) {
	repo := t.TempDir()
	runGit(t, repo, "init")
	runGit(t, repo, "config", "user.email", "test@example.com")
	runGit(t, repo, "config", "user.name", "Test")

	file := filepath.Join(repo, "conflict.txt")
	original := "<<<<<<< HEAD\nleft\n=======\nright\n>>>>>>> topic\n"
	if err := os.WriteFile(file, []byte(original), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}

	patch := buildFullFilePatch("conflict.txt", original, "left\n")

	patchFile := filepath.Join(repo, "patch.diff")
	if err := os.WriteFile(patchFile, []byte(patch), 0o644); err != nil {
		t.Fatalf("write patch: %v", err)
	}

	cmd := exec.Command("git", "apply", "--check", "--recount", patchFile)
	cmd.Dir = repo
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git apply --check failed: %v\n%s", err, string(out))
	}
}

func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v failed: %v\n%s", args, err, string(out))
	}
}
