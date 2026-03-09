package cmd

import (
	"os"
	"strings"
	"testing"

	cfgpkg "github.com/hjun1052/xgit/internal/config"
)

func TestAdditionalCommandsReachRunE(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	cfg := cfgpkg.Default()
	cfg.DefaultProvider = "mock"
	cfg.ValidationMode = "off"
	if err := cfgpkg.Save(cfg); err != nil {
		t.Fatalf("save config: %v", err)
	}

	oldwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	tmp := t.TempDir()
	if err := os.Chdir(tmp); err != nil {
		t.Fatalf("chdir: %v", err)
	}
	t.Cleanup(func() { _ = os.Chdir(oldwd) })

	doctorOut := mustExecRoot(t, "doctor")
	if !strings.Contains(doctorOut, "# xgit doctor") {
		t.Fatalf("expected doctor output, got %q", doctorOut)
	}

	if _, err := execRoot("sync", "--write-report=false"); err != nil {
		t.Fatalf("expected sync command to work outside git repo, got %v", err)
	}
	doGitOut := mustExecRoot(t, "do-git", "show", "me", "the", "commands", "to", "compare", "my", "branch", "with", "main", "--provider", "mock")
	if !strings.Contains(doGitOut, "Recommended command set:") {
		t.Fatalf("expected do-git output, got %q", doGitOut)
	}

	repoRequiredCases := [][]string{
		{"commit", "--provider", "mock"},
		{"map"},
		{"why", "Add", "--provider", "mock"},
		{"compare", "main", "HEAD", "--provider", "mock"},
		{"explain", "commit", "HEAD", "--provider", "mock"},
		{"explain", "file", "README.md", "--provider", "mock"},
		{"explain", "history", "main..HEAD", "--provider", "mock"},
		{"feature", "list"},
		{"feature", "stash", "demo", "calc.go"},
		{"feature", "pop", "demo"},
		{"feature", "apply", "demo"},
		{"repo", "merge", "https://example.com/repo.git", "vendor/repo"},
		{"repo", "separate", "lib"},
		{"auto", "--provider", "mock"},
		{"rebase", "main", "--provider", "mock"},
		{"pr-split", "--provider", "mock"},
		{"safe-refactor", "--provider", "mock"},
		{"deadcode"},
	}

	for _, args := range repoRequiredCases {
		out, err := execRoot(args...)
		if err == nil {
			t.Fatalf("expected command %v to fail outside a git repo", args)
		}
		if !strings.Contains(err.Error(), "not a git repository") && !strings.Contains(out, "not a git repository") {
			t.Fatalf("expected git repo error for %v, err=%v out=%q", args, err, out)
		}
	}
}
