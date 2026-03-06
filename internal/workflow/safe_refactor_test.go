package workflow

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hjun1052/xgit/internal/gitutil"
)

func TestRunSafeRefactorSuccessAutoApply(t *testing.T) {
	repo := initSafeRefactorRepo(t, true)
	enterRepo(t, repo)
	t.Setenv("XGIT_NO_SPINNER", "1")

	cfg := mockTestConfig()
	cfg.ValidationMode = "off"

	if err := RunSafeRefactor(context.Background(), cfg, SafeRefactorOptions{
		Base:      "main",
		Focus:     "structure",
		AutoApply: true,
		Runtime:   RuntimeOptions{Provider: "mock"},
	}); err != nil {
		t.Fatalf("RunSafeRefactor(auto-apply success): %v", err)
	}
}

func TestRunSafeRefactorValidationFailureRollback(t *testing.T) {
	repo := initSafeRefactorRepo(t, true)
	enterRepo(t, repo)
	t.Setenv("XGIT_NO_SPINNER", "1")

	cfg := mockTestConfig()
	cfg.ValidationMode = "auto-detect"
	cfg.TestCommand = "definitely-not-a-real-command-xyz"

	err := RunSafeRefactor(context.Background(), cfg, SafeRefactorOptions{
		Base:      "main",
		Focus:     "structure",
		AutoApply: true,
		Runtime:   RuntimeOptions{Provider: "mock"},
	})
	if err == nil || !strings.Contains(err.Error(), "changes were rolled back") {
		t.Fatalf("expected rollback error, got %v", err)
	}

	status, statusErr := gitutil.StatusPorcelain()
	if statusErr != nil {
		t.Fatalf("StatusPorcelain: %v", statusErr)
	}
	if strings.TrimSpace(status) != "" {
		t.Fatalf("expected clean tree after rollback, got status:\n%s", status)
	}
}

func TestRunSafeRefactorValidationFailureNoRollback(t *testing.T) {
	repo := initSafeRefactorRepo(t, true)
	enterRepo(t, repo)
	t.Setenv("XGIT_NO_SPINNER", "1")

	cfg := mockTestConfig()
	cfg.ValidationMode = "auto-detect"
	cfg.TestCommand = "definitely-not-a-real-command-xyz"

	err := RunSafeRefactor(context.Background(), cfg, SafeRefactorOptions{
		Base:       "main",
		Focus:      "structure",
		AutoApply:  true,
		NoRollback: true,
		Runtime:    RuntimeOptions{Provider: "mock"},
	})
	if err == nil {
		t.Fatalf("expected validation failure with no-rollback")
	}
	if strings.Contains(err.Error(), "rolled back") {
		t.Fatalf("did not expect rollback wrapper when --no-rollback is set, got %v", err)
	}
}

func TestRunSafeRefactorNoDiffError(t *testing.T) {
	repo := initSafeRefactorRepo(t, false)
	enterRepo(t, repo)
	t.Setenv("XGIT_NO_SPINNER", "1")

	cfg := mockTestConfig()
	cfg.ValidationMode = "off"

	err := RunSafeRefactor(context.Background(), cfg, SafeRefactorOptions{
		Base:      "main",
		Focus:     "structure",
		AutoApply: true,
		Runtime:   RuntimeOptions{Provider: "mock"},
	})
	if err == nil || !strings.Contains(err.Error(), "no diff between main and HEAD") {
		t.Fatalf("expected no-diff error, got %v", err)
	}
}

func TestRunSafeRefactorManualApprovalSkipsInNonInteractive(t *testing.T) {
	repo := initSafeRefactorRepo(t, true)
	enterRepo(t, repo)
	t.Setenv("XGIT_NO_SPINNER", "1")

	cfg := mockTestConfig()
	cfg.ValidationMode = "off"
	cfg.ApprovalMode = "manual"

	before, err := os.ReadFile(filepath.Join(repo, "README.md"))
	if err != nil {
		t.Fatalf("read README before: %v", err)
	}

	out := captureStdout(t, func() {
		if err := RunSafeRefactor(context.Background(), cfg, SafeRefactorOptions{
			Base:      "main",
			Focus:     "structure",
			AutoApply: false,
			Runtime:   RuntimeOptions{Provider: "mock"},
		}); err != nil {
			t.Fatalf("RunSafeRefactor(manual skip): %v", err)
		}
	})
	if !strings.Contains(out, "Skipped patch apply.") {
		t.Fatalf("expected skip output, got %q", out)
	}

	after, err := os.ReadFile(filepath.Join(repo, "README.md"))
	if err != nil {
		t.Fatalf("read README after: %v", err)
	}
	if string(before) != string(after) {
		t.Fatalf("expected README unchanged when patch apply is skipped")
	}
}

func initSafeRefactorRepo(t *testing.T, withTopicChange bool) string {
	t.Helper()
	repo := t.TempDir()
	runCmdWorkflow(t, repo, "git", "init", "-b", "main")
	runCmdWorkflow(t, repo, "git", "config", "user.email", "test@example.com")
	runCmdWorkflow(t, repo, "git", "config", "user.name", "Test")

	writeFileForTest(t, filepath.Join(repo, "go.mod"), "module safe-refactor-test\n\ngo 1.22\n")
	writeFileForTest(t, filepath.Join(repo, "README.md"), "# Project\n\n")
	writeFileForTest(t, filepath.Join(repo, "calc.go"), "package calc\n\nfunc Add(a, b int) int { return a + b }\n")
	runCmdWorkflow(t, repo, "git", "add", ".")
	runCmdWorkflow(t, repo, "git", "commit", "-m", "init")

	if withTopicChange {
		runCmdWorkflow(t, repo, "git", "checkout", "-b", "topic")
		writeFileForTest(t, filepath.Join(repo, "calc.go"), "package calc\n\nfunc Add(a, b int) int { return a + b + 1 }\n")
		runCmdWorkflow(t, repo, "git", "add", "calc.go")
		runCmdWorkflow(t, repo, "git", "commit", "-m", "topic change")
	}
	return repo
}
