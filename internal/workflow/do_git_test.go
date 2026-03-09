package workflow

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestCurrentRepositoryContextPrefersLocalMainWithoutRemote(t *testing.T) {
	repo := initGoCalcRepo(t)
	enterRepo(t, repo)

	runCmdWorkflow(t, repo, "git", "checkout", "-b", "feature/local")
	writeFileForTest(t, filepath.Join(repo, "calc.go"), `package calc

func Add(a, b int) int {
	return a + b + 1
}
`)

	got := currentRepositoryContext()
	if !strings.Contains(got, "Remotes: (none)") {
		t.Fatalf("expected no-remotes marker, got %q", got)
	}
	if !strings.Contains(got, "Preferred comparison base: main") {
		t.Fatalf("expected local main preference, got %q", got)
	}
}

func TestCurrentRepositoryContextPrefersOriginMainWhenTrackingRefExists(t *testing.T) {
	repo := initGoCalcRepo(t)
	enterRepo(t, repo)

	remoteRoot := t.TempDir()
	remote := filepath.Join(remoteRoot, "origin.git")
	runCmdWorkflow(t, remoteRoot, "git", "init", "--bare", remote)
	runCmdWorkflow(t, repo, "git", "remote", "add", "origin", remote)
	runCmdWorkflow(t, repo, "git", "push", "-u", "origin", "main")

	got := currentRepositoryContext()
	if !strings.Contains(got, "Remotes: origin") {
		t.Fatalf("expected origin remote, got %q", got)
	}
	if !strings.Contains(got, "Preferred comparison base: origin/main") {
		t.Fatalf("expected origin/main preference, got %q", got)
	}
}
