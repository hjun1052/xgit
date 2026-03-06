package workflow

import (
	"context"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"
)

func TestRunCommitApplyAndRangeGuard(t *testing.T) {
	repo := initGoCalcRepo(t)
	enterRepo(t, repo)
	t.Setenv("XGIT_NO_SPINNER", "1")

	// Add one committed change so HEAD~1..HEAD is a valid non-empty range.
	stageCommitChange(t, repo, 9)
	runCmdWorkflow(t, repo, "git", "commit", "-m", "history change")

	// Prepare staged changes for --apply path.
	writeFileForTest(t, "calc.go", `package calc

func Add(a, b int) int {
	return a + b + 10
}
`)
	runCmdWorkflow(t, repo, "git", "add", "calc.go")

	cfg := mockTestConfig()
	err := RunCommit(context.Background(), cfg, CommitOptions{
		Apply:   true,
		Range:   "HEAD~1..HEAD",
		Runtime: RuntimeOptions{Provider: "mock"},
	})
	if err == nil || !strings.Contains(err.Error(), "--apply cannot be used with --range") {
		t.Fatalf("expected apply+range validation error, got %v", err)
	}

	if err := RunCommit(context.Background(), cfg, CommitOptions{
		Apply:             true,
		InteractivePrompt: false,
		Runtime:           RuntimeOptions{Provider: "mock"},
	}); err != nil {
		t.Fatalf("RunCommit(apply): %v", err)
	}

	msg, err := gitutilRun(t, repo, "log", "-1", "--pretty=%B")
	if err != nil {
		t.Fatalf("git log: %v", err)
	}
	if !strings.Contains(msg, "chore: mock generated commit message") {
		t.Fatalf("expected mock commit message, got %q", msg)
	}
}

func TestRunCommitInteractiveChoices(t *testing.T) {
	t.Setenv("XGIT_NO_SPINNER", "1")

	t.Run("n skips commit", func(t *testing.T) {
		repo := initGoCalcRepo(t)
		enterRepo(t, repo)
		stageCommitChange(t, repo, 2)

		restoreInteractive := forceInteractiveInputForTest(t, true)
		defer restoreInteractive()
		restoreStdin := provideStdinLines(t, "n\n")
		defer restoreStdin()

		cfg := mockTestConfig()
		out := captureStdout(t, func() {
			if err := RunCommit(context.Background(), cfg, CommitOptions{
				InteractivePrompt: true,
				Runtime:           RuntimeOptions{Provider: "mock"},
			}); err != nil {
				t.Fatalf("RunCommit(interactive n): %v", err)
			}
		})
		if !strings.Contains(out, "Commit skipped.") {
			t.Fatalf("expected skip message, got %q", out)
		}
		count, err := gitutilRun(t, repo, "rev-list", "--count", "HEAD")
		if err != nil {
			t.Fatalf("git rev-list: %v", err)
		}
		if strings.TrimSpace(count) != "1" {
			t.Fatalf("expected commit count to stay at 1, got %q", count)
		}
	})

	t.Run("invalid choice then n", func(t *testing.T) {
		repo := initGoCalcRepo(t)
		enterRepo(t, repo)
		stageCommitChange(t, repo, 3)

		restoreInteractive := forceInteractiveInputForTest(t, true)
		defer restoreInteractive()
		restoreStdin := provideStdinLines(t, "maybe\nn\n")
		defer restoreStdin()

		cfg := mockTestConfig()
		out := captureStdout(t, func() {
			if err := RunCommit(context.Background(), cfg, CommitOptions{
				InteractivePrompt: true,
				Runtime:           RuntimeOptions{Provider: "mock"},
			}); err != nil {
				t.Fatalf("RunCommit(interactive invalid): %v", err)
			}
		})
		if !strings.Contains(out, "Please enter y, m, or n.") {
			t.Fatalf("expected invalid choice warning, got %q", out)
		}
	})

	t.Run("m rewrite then y commit", func(t *testing.T) {
		repo := initGoCalcRepo(t)
		enterRepo(t, repo)
		stageCommitChange(t, repo, 4)

		restoreInteractive := forceInteractiveInputForTest(t, true)
		defer restoreInteractive()
		restoreStdin := provideStdinLines(t, "m\nmake it concise\ny\n")
		defer restoreStdin()

		cfg := mockTestConfig()
		out := captureStdout(t, func() {
			if err := RunCommit(context.Background(), cfg, CommitOptions{
				InteractivePrompt: true,
				Runtime:           RuntimeOptions{Provider: "mock"},
			}); err != nil {
				t.Fatalf("RunCommit(interactive modify): %v", err)
			}
		})
		if !strings.Contains(out, "Rewritten commit message:") {
			t.Fatalf("expected rewritten message section, got %q", out)
		}

		count, err := gitutilRun(t, repo, "rev-list", "--count", "HEAD")
		if err != nil {
			t.Fatalf("git rev-list: %v", err)
		}
		if strings.TrimSpace(count) != "2" {
			t.Fatalf("expected commit count 2 after y apply, got %q", count)
		}
	})
}

func stageCommitChange(t *testing.T, repo string, delta int) {
	t.Helper()
	writeFileForTest(t, "calc.go", "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b + "+strconv.Itoa(delta)+"\n}\n")
	runCmdWorkflow(t, repo, "git", "add", "calc.go")
}

func forceInteractiveInputForTest(t *testing.T, interactive bool) func() {
	t.Helper()
	prev := interactiveInputCheck
	interactiveInputCheck = func() (bool, error) {
		return interactive, nil
	}
	return func() { interactiveInputCheck = prev }
}

func provideStdinLines(t *testing.T, input string) func() {
	t.Helper()
	prev := os.Stdin
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	if _, err := w.WriteString(input); err != nil {
		t.Fatalf("write stdin: %v", err)
	}
	_ = w.Close()
	os.Stdin = r
	return func() {
		os.Stdin = prev
		_ = r.Close()
	}
}

func gitutilRun(t *testing.T, dir string, args ...string) (string, error) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	return string(out), err
}
