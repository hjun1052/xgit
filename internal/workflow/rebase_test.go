package workflow

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hjun1052/xgit/internal/gitutil"
)

func TestRunRebaseRequiresTarget(t *testing.T) {
	repo := initGoCalcRepo(t)
	enterRepo(t, repo)
	t.Setenv("XGIT_NO_SPINNER", "1")

	cfg := mockTestConfig()
	err := RunRebase(context.Background(), cfg, RebaseOptions{
		Onto:        "",
		AutoResolve: true,
		Runtime:     RuntimeOptions{Provider: "mock"},
	})
	if err == nil || !strings.Contains(err.Error(), "provide rebase target") {
		t.Fatalf("expected missing target error, got %v", err)
	}
}

func TestRunRebaseRequiresAutoResolveWhenInProgress(t *testing.T) {
	repo := initRebaseConflictRepo(t)
	enterRepo(t, repo)
	t.Setenv("XGIT_NO_SPINNER", "1")

	cmd := exec.Command("git", "rebase", "main")
	cmd.Dir = repo
	if out, err := cmd.CombinedOutput(); err == nil {
		t.Fatalf("expected rebase conflict, got success: %s", string(out))
	}

	cfg := mockTestConfig()
	err := RunRebase(context.Background(), cfg, RebaseOptions{
		AutoResolve: false,
		Runtime:     RuntimeOptions{Provider: "mock"},
	})
	if err == nil || !strings.Contains(err.Error(), "rerun with --auto-resolve") {
		t.Fatalf("expected auto-resolve required error, got %v", err)
	}
}

func TestRunRebaseAbortPath(t *testing.T) {
	repo := initRebaseConflictRepo(t)
	enterRepo(t, repo)
	t.Setenv("XGIT_NO_SPINNER", "1")

	cmd := exec.Command("git", "rebase", "main")
	cmd.Dir = repo
	if out, err := cmd.CombinedOutput(); err == nil {
		t.Fatalf("expected rebase conflict, got success: %s", string(out))
	}

	cfg := mockTestConfig()
	if err := RunRebase(context.Background(), cfg, RebaseOptions{
		Abort: true,
	}); err != nil {
		t.Fatalf("RunRebase(abort): %v", err)
	}

	inProgress, err := gitutil.RebaseInProgress()
	if err != nil {
		t.Fatalf("RebaseInProgress: %v", err)
	}
	if inProgress {
		t.Fatalf("expected no in-progress rebase after abort")
	}
}

func TestRunRebaseNoConflictFastPath(t *testing.T) {
	repo := initGoCalcRepo(t)
	enterRepo(t, repo)
	t.Setenv("XGIT_NO_SPINNER", "1")

	runCmdWorkflow(t, repo, "git", "checkout", "-b", "topic")
	writeFileForTest(t, "topic.txt", "topic\n")
	runCmdWorkflow(t, repo, "git", "add", "topic.txt")
	runCmdWorkflow(t, repo, "git", "commit", "-m", "topic change")

	runCmdWorkflow(t, repo, "git", "checkout", "main")
	writeFileForTest(t, "main.txt", "main\n")
	runCmdWorkflow(t, repo, "git", "add", "main.txt")
	runCmdWorkflow(t, repo, "git", "commit", "-m", "main change")

	runCmdWorkflow(t, repo, "git", "checkout", "topic")

	cfg := mockTestConfig()
	if err := RunRebase(context.Background(), cfg, RebaseOptions{
		Onto:        "main",
		AutoResolve: true,
		Runtime:     RuntimeOptions{Provider: "mock"},
	}); err != nil {
		t.Fatalf("RunRebase(no conflict): %v", err)
	}
}

func TestRunRebaseStartErrorWhenTargetInvalid(t *testing.T) {
	repo := initGoCalcRepo(t)
	enterRepo(t, repo)
	t.Setenv("XGIT_NO_SPINNER", "1")

	cfg := mockTestConfig()
	err := RunRebase(context.Background(), cfg, RebaseOptions{
		Onto:        "does-not-exist-branch",
		AutoResolve: true,
		Runtime:     RuntimeOptions{Provider: "mock"},
	})
	if err == nil {
		t.Fatalf("expected start error for invalid target")
	}
}

func TestRunRebaseMaxRoundsLimit(t *testing.T) {
	repo := initRebaseConflictRepo(t)
	enterRepo(t, repo)
	t.Setenv("XGIT_NO_SPINNER", "1")
	t.Setenv("XGIT_MOCK_MERGE_MODE", "ours")

	prev := rebaseMaxRounds
	rebaseMaxRounds = 2
	t.Cleanup(func() { rebaseMaxRounds = prev })

	cfg := mockTestConfig()
	err := RunRebase(context.Background(), cfg, RebaseOptions{
		Onto:        "main",
		AutoResolve: true,
		AutoApply:   false, // non-interactive tests will skip apply, leaving conflicts unresolved
		Runtime:     RuntimeOptions{Provider: "mock"},
	})
	if err == nil || !strings.Contains(err.Error(), "rebase did not finish after 2 rounds") {
		t.Fatalf("expected max-rounds error, got %v", err)
	}

	_ = gitutil.RebaseAbort()
}

func TestRunRebaseContinueFailureWhileInProgressWithoutConflicts(t *testing.T) {
	repo := initGoCalcRepo(t)
	enterRepo(t, repo)
	t.Setenv("XGIT_NO_SPINNER", "1")

	out, err := exec.Command("git", "rev-parse", "--git-path", "rebase-merge").CombinedOutput()
	if err != nil {
		t.Fatalf("rev-parse --git-path rebase-merge failed: %v (%s)", err, string(out))
	}
	rebasePath := strings.TrimSpace(string(out))
	if !filepath.IsAbs(rebasePath) {
		rebasePath = filepath.Join(repo, rebasePath)
	}
	if err := os.MkdirAll(rebasePath, 0o755); err != nil {
		t.Fatalf("mkdir fake rebase path: %v", err)
	}

	cfg := mockTestConfig()
	err = RunRebase(context.Background(), cfg, RebaseOptions{
		AutoResolve: true,
		Runtime:     RuntimeOptions{Provider: "mock"},
	})
	if err == nil || !strings.Contains(err.Error(), "git rebase --continue failed while rebase is still in progress") {
		t.Fatalf("expected rebase-continue in-progress error, got %v", err)
	}
}
