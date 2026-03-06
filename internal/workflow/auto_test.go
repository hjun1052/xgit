package workflow

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/hjun1052/xgit/internal/gitutil"
	"github.com/hjun1052/xgit/internal/validation"
)

func TestRunAutoReturnsShellExecutionRequired(t *testing.T) {
	repo := initGoCalcRepo(t)
	enterRepo(t, repo)
	t.Setenv("XGIT_NO_SPINNER", "1")

	cfg := mockTestConfig()
	cfg.AllowShellCommands = false

	err := RunAuto(context.Background(), cfg, AutoOptions{
		Base:    "main",
		TestCmd: "go test ./... && echo done",
		Runtime: RuntimeOptions{Provider: "mock"},
	})
	if !errors.Is(err, validation.ErrShellExecutionRequired) {
		t.Fatalf("expected ErrShellExecutionRequired, got %v", err)
	}
}

func TestRunAutoReturnsInvalidCommand(t *testing.T) {
	repo := initGoCalcRepo(t)
	enterRepo(t, repo)
	t.Setenv("XGIT_NO_SPINNER", "1")

	cfg := mockTestConfig()
	cfg.AllowShellCommands = false

	err := RunAuto(context.Background(), cfg, AutoOptions{
		Base:    "main",
		TestCmd: "definitely-not-a-real-command-xyz",
		Runtime: RuntimeOptions{Provider: "mock"},
	})
	if !errors.Is(err, validation.ErrInvalidCommand) {
		t.Fatalf("expected ErrInvalidCommand, got %v", err)
	}
}

func TestRunAutoResolvesConflictsPath(t *testing.T) {
	repo := initMergeConflictRepo(t)
	enterRepo(t, repo)
	t.Setenv("XGIT_NO_SPINNER", "1")
	t.Setenv("XGIT_MOCK_MERGE_MODE", "ours")

	cfg := mockTestConfig()
	err := RunAuto(context.Background(), cfg, AutoOptions{
		Aggressive: true,
		Runtime:    RuntimeOptions{Provider: "mock"},
	})
	if err != nil {
		t.Fatalf("RunAuto(conflicts): %v", err)
	}

	conflicts, err := gitutil.ConflictedFiles()
	if err != nil {
		t.Fatalf("ConflictedFiles: %v", err)
	}
	if len(conflicts) != 0 {
		t.Fatalf("expected conflicts to be resolved, got %v", conflicts)
	}
}

func TestRunAutoReviewAndStagedCommitPaths(t *testing.T) {
	t.Setenv("XGIT_NO_SPINNER", "1")

	t.Run("review path when branch has committed diff", func(t *testing.T) {
		repo := initGoCalcRepo(t)
		enterRepo(t, repo)

		writeFileForTest(t, "README.md", "# demo\n")
		runCmdWorkflow(t, repo, "git", "add", "README.md")
		runCmdWorkflow(t, repo, "git", "commit", "-m", "docs change for review")

		cfg := mockTestConfig()
		out := captureStdout(t, func() {
			if err := RunAuto(context.Background(), cfg, AutoOptions{
				Base:    "HEAD~1",
				TestCmd: "go test ./...",
				Runtime: RuntimeOptions{Provider: "mock"},
			}); err != nil {
				t.Fatalf("RunAuto(review): %v", err)
			}
		})
		if !strings.Contains(out, "Auto running review against HEAD~1") {
			t.Fatalf("expected review path output, got %q", out)
		}
		if !strings.Contains(out, "Risk score: low") {
			t.Fatalf("expected review content in output, got %q", out)
		}
	})

	t.Run("staged diff path generates commit message", func(t *testing.T) {
		repo := initGoCalcRepo(t)
		enterRepo(t, repo)

		writeFileForTest(t, "notes.md", "- staged change\n")
		runCmdWorkflow(t, repo, "git", "add", "notes.md")

		cfg := mockTestConfig()
		out := captureStdout(t, func() {
			if err := RunAuto(context.Background(), cfg, AutoOptions{
				Base:    "main",
				TestCmd: "go test ./...",
				Runtime: RuntimeOptions{Provider: "mock"},
			}); err != nil {
				t.Fatalf("RunAuto(staged): %v", err)
			}
		})
		if !strings.Contains(out, "Auto generating commit message from staged changes") {
			t.Fatalf("expected staged commit path output, got %q", out)
		}
		if !strings.Contains(out, "chore: mock generated commit message") {
			t.Fatalf("expected commit message output, got %q", out)
		}
	})
}
