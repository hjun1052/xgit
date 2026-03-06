package workflow

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunPRSplitInvalidModelPlan(t *testing.T) {
	repo := initGoCalcRepo(t)
	enterRepo(t, repo)
	t.Setenv("XGIT_NO_SPINNER", "1")
	t.Setenv("XGIT_MOCK_PRSPLIT_MODE", "invalid-json")

	writeFileForTest(t, "README.md", "# changed\n")
	runCmdWorkflow(t, repo, "git", "add", "README.md")
	runCmdWorkflow(t, repo, "git", "commit", "-m", "docs change")

	cfg := mockTestConfig()
	err := RunPRSplit(context.Background(), cfg, PRSplitOptions{
		Base:    "HEAD~1",
		Apply:   false,
		Runtime: RuntimeOptions{Provider: "mock"},
	})
	if err == nil || !strings.Contains(err.Error(), "not valid JSON plan") {
		t.Fatalf("expected invalid plan error, got %v", err)
	}
}

func TestRunPRSplitApplyExistingBranchAndCommitFailure(t *testing.T) {
	t.Setenv("XGIT_NO_SPINNER", "1")

	t.Run("existing branch error when force is false", func(t *testing.T) {
		repo := initGoCalcRepo(t)
		enterRepo(t, repo)

		writeFileForTest(t, "README.md", "# changed\n")
		runCmdWorkflow(t, repo, "git", "add", "README.md")
		runCmdWorkflow(t, repo, "git", "commit", "-m", "docs change")
		runCmdWorkflow(t, repo, "git", "branch", "split/01-core")

		cfg := mockTestConfig()
		err := RunPRSplit(context.Background(), cfg, PRSplitOptions{
			Base:    "HEAD~1",
			Apply:   true,
			Prefix:  "split",
			Force:   false,
			Runtime: RuntimeOptions{Provider: "mock"},
		})
		if err == nil || !strings.Contains(err.Error(), "create branch split/01-core") {
			t.Fatalf("expected existing branch error, got %v", err)
		}
	})

	t.Run("commit failure bubbles up", func(t *testing.T) {
		repo := initGoCalcRepo(t)
		enterRepo(t, repo)

		writeFileForTest(t, "README.md", "# changed\n")
		runCmdWorkflow(t, repo, "git", "add", "README.md")
		runCmdWorkflow(t, repo, "git", "commit", "-m", "docs change")
		writeFileForTest(t, filepath.Join(repo, ".git", "hooks", "pre-commit"), "#!/bin/sh\nexit 1\n")
		runCmdWorkflow(t, repo, "chmod", "+x", filepath.Join(repo, ".git", "hooks", "pre-commit"))

		cfg := mockTestConfig()
		err := RunPRSplit(context.Background(), cfg, PRSplitOptions{
			Base:    "HEAD~1",
			Apply:   true,
			Prefix:  "splitx",
			Force:   true,
			Runtime: RuntimeOptions{Provider: "mock"},
		})
		if err == nil || !strings.Contains(err.Error(), "commit splitx/01-core") {
			t.Fatalf("expected commit failure error, got %v", err)
		}
	})
}

func TestRunPRSplitDefaultPrefixAndSanitizedFallbackName(t *testing.T) {
	repo := initGoCalcRepo(t)
	enterRepo(t, repo)
	t.Setenv("XGIT_NO_SPINNER", "1")
	t.Setenv("XGIT_MOCK_PRSPLIT_MODE", "empty-name")

	writeFileForTest(t, "README.md", "# changed\n")
	runCmdWorkflow(t, repo, "git", "add", "README.md")
	runCmdWorkflow(t, repo, "git", "commit", "-m", "docs change")

	cfg := mockTestConfig()
	out := captureStdout(t, func() {
		if err := RunPRSplit(context.Background(), cfg, PRSplitOptions{
			Base:    "HEAD~1",
			Apply:   true,
			Prefix:  "",
			Force:   true,
			Runtime: RuntimeOptions{Provider: "mock"},
		}); err != nil {
			t.Fatalf("RunPRSplit(default prefix): %v", err)
		}
	})
	if !strings.Contains(out, "split/01-chunk-01") {
		t.Fatalf("expected sanitized fallback branch name output, got %q", out)
	}
}
