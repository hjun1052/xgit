package workflow

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	cfgpkg "github.com/hjun1052/xgit/internal/config"
)

func TestRunReviewAndEnhancePaths(t *testing.T) {
	repo := initGoCalcRepo(t)
	enterRepo(t, repo)
	t.Setenv("XGIT_NO_SPINNER", "1")

	writeFileForTest(t, filepath.Join(repo, "calc.go"), `package calc

func Add(a, b int) int {
	if a == 0 {
		return b
	}
	return a + b
}
`)
	runCmdWorkflow(t, repo, "git", "add", "calc.go")
	runCmdWorkflow(t, repo, "git", "commit", "-m", "refactor add")

	cfg := mockTestConfig()

	err := RunReview(context.Background(), cfg, ReviewOptions{
		Base:    "HEAD~1",
		Format:  "bad",
		Runtime: RuntimeOptions{Provider: "mock"},
	})
	if err == nil || !strings.Contains(err.Error(), "format must be md or json") {
		t.Fatalf("expected review format validation error, got %v", err)
	}

	reviewOut := captureStdout(t, func() {
		if err := RunReview(context.Background(), cfg, ReviewOptions{
			Base:    "HEAD~1",
			Format:  "md",
			Runtime: RuntimeOptions{Provider: "mock"},
		}); err != nil {
			t.Fatalf("RunReview: %v", err)
		}
	})
	if !strings.Contains(reviewOut, "Risk score: low") {
		t.Fatalf("expected mock review output, got %q", reviewOut)
	}

	if err := RunEnhance(context.Background(), cfg, EnhanceOptions{
		Focus:   "invalid",
		Runtime: RuntimeOptions{Provider: "mock"},
	}); err == nil || !strings.Contains(err.Error(), "focus must be one of") {
		t.Fatalf("expected enhance focus validation error, got %v", err)
	}

	writeFileForTest(t, filepath.Join(repo, "calc.go"), `package calc

func Add(a, b int) int {
	return a + b + 0
}
`)
	enhanceOut := captureStdout(t, func() {
		if err := RunEnhance(context.Background(), cfg, EnhanceOptions{
			Focus:   "readability",
			Runtime: RuntimeOptions{Provider: "mock"},
		}); err != nil {
			t.Fatalf("RunEnhance: %v", err)
		}
	})
	if !strings.Contains(enhanceOut, "Improvement ideas:") {
		t.Fatalf("expected enhance output, got %q", enhanceOut)
	}
}

func TestRunCommitExplainAndMapPaths(t *testing.T) {
	repo := initGoCalcRepo(t)
	enterRepo(t, repo)
	t.Setenv("XGIT_NO_SPINNER", "1")

	writeFileForTest(t, filepath.Join(repo, "calc.go"), `package calc

func Add(a, b int) int {
	return a + b + 0
}
`)
	runCmdWorkflow(t, repo, "git", "add", "calc.go")
	runCmdWorkflow(t, repo, "git", "commit", "-m", "noop change")

	cfg := mockTestConfig()

	commitOut := captureStdout(t, func() {
		if err := RunCommit(context.Background(), cfg, CommitOptions{
			Range:             "HEAD~1..HEAD",
			InteractivePrompt: false,
			Runtime:           RuntimeOptions{Provider: "mock"},
		}); err != nil {
			t.Fatalf("RunCommit: %v", err)
		}
	})
	if !strings.Contains(commitOut, "chore: mock generated commit message") {
		t.Fatalf("expected commit message output, got %q", commitOut)
	}

	historyOut := captureStdout(t, func() {
		if err := RunExplainHistory(context.Background(), cfg, ExplainHistoryOptions{
			Limit:   10,
			Runtime: RuntimeOptions{Provider: "mock"},
		}); err != nil {
			t.Fatalf("RunExplainHistory: %v", err)
		}
	})
	if !strings.Contains(historyOut, "Timeline summary:") {
		t.Fatalf("expected history explanation output, got %q", historyOut)
	}

	compareOut := captureStdout(t, func() {
		if err := RunCompare(context.Background(), cfg, CompareOptions{
			Left:    "HEAD~1",
			Right:   "HEAD",
			Format:  "md",
			Runtime: RuntimeOptions{Provider: "mock"},
		}); err != nil {
			t.Fatalf("RunCompare: %v", err)
		}
	})
	if !strings.Contains(compareOut, "Summary:") {
		t.Fatalf("expected compare output, got %q", compareOut)
	}

	fileOut := captureStdout(t, func() {
		if err := RunExplainFile(context.Background(), cfg, ExplainFileOptions{
			Path:    "calc.go",
			Runtime: RuntimeOptions{Provider: "mock"},
		}); err != nil {
			t.Fatalf("RunExplainFile: %v", err)
		}
	})
	if !strings.Contains(fileOut, "mock response for task=explain-file") {
		t.Fatalf("expected explain-file mock output, got %q", fileOut)
	}

	mapOut := captureStdout(t, func() {
		if err := RunMap(context.Background(), cfg, MapOptions{}); err != nil {
			t.Fatalf("RunMap: %v", err)
		}
	})
	if !strings.Contains(mapOut, "# Repo map") {
		t.Fatalf("expected repo map output, got %q", mapOut)
	}

	writeFileForTest(t, filepath.Join(repo, "img.png"), string([]byte{0x89, 0x50, 0x4e, 0x47, 0x00, 0x01}))
	err := RunExplainFile(context.Background(), cfg, ExplainFileOptions{
		Path:    "img.png",
		Runtime: RuntimeOptions{Provider: "mock"},
	})
	if err == nil || !strings.Contains(err.Error(), "binary/non-text file") {
		t.Fatalf("expected binary-file explain error, got %v", err)
	}

	doGitOut := captureStdout(t, func() {
		if err := RunDoGit(context.Background(), cfg, DoGitOptions{
			Goal:    "compare my branch with main and inspect the risky files first",
			Runtime: RuntimeOptions{Provider: "mock"},
		}); err != nil {
			t.Fatalf("RunDoGit: %v", err)
		}
	})
	if !strings.Contains(doGitOut, "Recommended command set:") {
		t.Fatalf("expected do-git output, got %q", doGitOut)
	}
}

func TestRunAutoNoActionAndAggressiveFix(t *testing.T) {
	repo := initGoCalcRepo(t)
	enterRepo(t, repo)
	t.Setenv("XGIT_NO_SPINNER", "1")

	cfg := mockTestConfig()

	autoNoActionOut := captureStdout(t, func() {
		if err := RunAuto(context.Background(), cfg, AutoOptions{
			Base:    "main",
			TestCmd: "go test ./...",
			Runtime: RuntimeOptions{Provider: "mock"},
		}); err != nil {
			t.Fatalf("RunAuto(no action): %v", err)
		}
	})
	if !strings.Contains(autoNoActionOut, "Auto completed. No actionable issues detected.") {
		t.Fatalf("expected no-action auto output, got %q", autoNoActionOut)
	}

	writeFileForTest(t, filepath.Join(repo, "calc.go"), `package calc

func Add(a, b int) int {
	return a + b + 1
}
`)
	autoFixOut := captureStdout(t, func() {
		if err := RunAuto(context.Background(), cfg, AutoOptions{
			Base:       "main",
			TestCmd:    "go test ./...",
			Aggressive: true,
			Runtime:    RuntimeOptions{Provider: "mock"},
		}); err != nil {
			t.Fatalf("RunAuto(aggressive fix): %v", err)
		}
	})
	if !strings.Contains(autoFixOut, "Auto detected failing tests. Running xgit test-fix.") {
		t.Fatalf("expected auto to detect failing tests, got %q", autoFixOut)
	}
	if !strings.Contains(autoFixOut, "test-fix applied and tests are now passing") {
		t.Fatalf("expected auto test-fix success output, got %q", autoFixOut)
	}

	runCmdWorkflow(t, repo, "go", "test", "./...")
}

func mockTestConfig() *cfgpkg.Config {
	cfg := cfgpkg.Default()
	cfg.DefaultProvider = "mock"
	cfg.ValidationMode = "off"
	cfg.ApprovalMode = "manual"
	return cfg
}

func initGoCalcRepo(t *testing.T) string {
	t.Helper()
	repo := t.TempDir()
	runCmdWorkflow(t, repo, "git", "init", "-b", "main")
	runCmdWorkflow(t, repo, "git", "config", "user.email", "test@example.com")
	runCmdWorkflow(t, repo, "git", "config", "user.name", "Test")

	writeFileForTest(t, filepath.Join(repo, "go.mod"), "module xgit-workflow-test\n\ngo 1.22\n")
	writeFileForTest(t, filepath.Join(repo, "calc.go"), `package calc

func Add(a, b int) int {
	return a + b
}
`)
	writeFileForTest(t, filepath.Join(repo, "calc_test.go"), `package calc

import "testing"

func TestAdd(t *testing.T) {
	if Add(1, 2) != 3 {
		t.Fatalf("expected 3")
	}
}
`)
	runCmdWorkflow(t, repo, "git", "add", ".")
	runCmdWorkflow(t, repo, "git", "commit", "-m", "init")
	return repo
}

func enterRepo(t *testing.T, repo string) {
	t.Helper()
	oldwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	if err := os.Chdir(repo); err != nil {
		t.Fatalf("chdir: %v", err)
	}
	t.Cleanup(func() { _ = os.Chdir(oldwd) })
}

func runCmdWorkflow(t *testing.T, dir, name string, args ...string) {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%s %v failed: %v\n%s", name, args, err, string(out))
	}
}

func writeFileForTest(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}
