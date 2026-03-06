package workflow

import (
	"context"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hjun1052/xgit/internal/gitutil"
)

func TestRunDocExplainWhyAndFeatureFlows(t *testing.T) {
	repo := initGoCalcRepo(t)
	enterRepo(t, repo)
	t.Setenv("XGIT_NO_SPINNER", "1")

	cfg := mockTestConfig()

	docOut := captureStdout(t, func() {
		if err := RunDoc(context.Background(), cfg, DocOptions{
			WriteToFile: false,
			Runtime:     RuntimeOptions{Provider: "mock"},
		}); err != nil {
			t.Fatalf("RunDoc(print): %v", err)
		}
	})
	if !strings.Contains(docOut, "# Mock README") {
		t.Fatalf("expected mock README output, got %q", docOut)
	}

	cfg.ApprovalMode = "auto"
	if err := RunDoc(context.Background(), cfg, DocOptions{
		WriteToFile: true,
		Path:        "DOC.md",
		Runtime:     RuntimeOptions{Provider: "mock"},
	}); err != nil {
		t.Fatalf("RunDoc(write): %v", err)
	}
	if _, err := gitutil.ReadFile("DOC.md"); err != nil {
		t.Fatalf("expected DOC.md to exist, got %v", err)
	}

	explainCommitOut := captureStdout(t, func() {
		if err := RunExplainCommit(context.Background(), cfg, ExplainCommitOptions{
			Hash:    "HEAD",
			Runtime: RuntimeOptions{Provider: "mock"},
		}); err != nil {
			t.Fatalf("RunExplainCommit: %v", err)
		}
	})
	if !strings.Contains(explainCommitOut, "mock response for task=explain-commit") {
		t.Fatalf("expected explain-commit mock output, got %q", explainCommitOut)
	}

	whyOut := captureStdout(t, func() {
		if err := RunWhy(context.Background(), cfg, WhyOptions{
			Symbol:  "Add",
			Runtime: RuntimeOptions{Provider: "mock"},
		}); err != nil {
			t.Fatalf("RunWhy: %v", err)
		}
	})
	if !strings.Contains(whyOut, "mock response for task=why-symbol") {
		t.Fatalf("expected why mock output, got %q", whyOut)
	}

	writeFileForTest(t, filepath.Join(repo, "calc.go"), `package calc

func Add(a, b int) int {
	return a + b + 100
}
`)
	if err := RunFeatureStash(context.Background(), cfg, FeatureStashOptions{
		Name:  "demo",
		Paths: []string{"calc.go"},
	}); err != nil {
		t.Fatalf("RunFeatureStash: %v", err)
	}
	listOut := captureStdout(t, func() {
		if err := RunFeatureList(context.Background(), cfg); err != nil {
			t.Fatalf("RunFeatureList: %v", err)
		}
	})
	if !strings.Contains(listOut, "xgit feature stashes:") {
		t.Fatalf("expected feature list output, got %q", listOut)
	}
	popOut := captureStdout(t, func() {
		if err := RunFeaturePop(context.Background(), cfg, FeaturePopOptions{
			Name: "demo",
			Drop: true,
		}); err != nil {
			t.Fatalf("RunFeaturePop: %v", err)
		}
	})
	if !strings.Contains(popOut, "Feature stash popped: demo") {
		t.Fatalf("expected feature pop output, got %q", popOut)
	}
}

func TestRunHistDebugAndSafeRefactorPaths(t *testing.T) {
	repo := initGoCalcRepo(t)
	enterRepo(t, repo)
	t.Setenv("XGIT_NO_SPINNER", "1")

	cfg := mockTestConfig()

	// Create a deterministic regression commit for bisect.
	writeFileForTest(t, filepath.Join(repo, "calc.go"), `package calc

func Add(a, b int) int {
	return a + b + 1
}
`)
	runCmdWorkflow(t, repo, "git", "add", "calc.go")
	runCmdWorkflow(t, repo, "git", "commit", "-m", "regression")

	histOut := captureStdout(t, func() {
		if err := RunHistDebug(context.Background(), cfg, HistDebugOptions{
			GoodRev:      "HEAD~1",
			BadRev:       "HEAD",
			TestCmd:      "go test ./...",
			Format:       "json",
			FlakyRetries: 1,
			Runtime:      RuntimeOptions{Provider: "mock"},
		}); err != nil {
			t.Fatalf("RunHistDebug: %v", err)
		}
	})
	if !strings.Contains(histOut, `"analysis"`) {
		t.Fatalf("expected hist-debug json output, got %q", histOut)
	}

	// Dirty tree should fail safe-refactor early.
	writeFileForTest(t, filepath.Join(repo, "README.md"), "# dirty\n")
	err := RunSafeRefactor(context.Background(), cfg, SafeRefactorOptions{
		Base:    "main",
		Focus:   "structure",
		Runtime: RuntimeOptions{Provider: "mock"},
	})
	if err == nil || !strings.Contains(err.Error(), "requires a clean working tree") {
		t.Fatalf("expected dirty-tree safe-refactor error, got %v", err)
	}
	runCmdWorkflow(t, repo, "git", "reset", "--hard", "HEAD")

	// Create a branch diff so safe-refactor proceeds to patch-apply path.
	runCmdWorkflow(t, repo, "git", "checkout", "-b", "safe-refactor-topic")
	writeFileForTest(t, filepath.Join(repo, "calc.go"), `package calc

func Add(a, b int) int {
	return a + b + 2
}
`)
	runCmdWorkflow(t, repo, "git", "add", "calc.go")
	runCmdWorkflow(t, repo, "git", "commit", "-m", "topic change")

	err = RunSafeRefactor(context.Background(), cfg, SafeRefactorOptions{
		Base:      "main",
		Focus:     "structure",
		AutoApply: true,
		Runtime:   RuntimeOptions{Provider: "mock"},
	})
	if err == nil {
		t.Fatalf("expected safe-refactor mock patch apply failure")
	}
}

func TestRunMergeJSONAndApplyAndRebase(t *testing.T) {
	t.Run("merge json out-of-scope warning path", func(t *testing.T) {
		repo := initMergeConflictRepo(t)
		enterRepo(t, repo)
		t.Setenv("XGIT_NO_SPINNER", "1")
		t.Setenv("XGIT_MOCK_MERGE_MODE", "out-of-scope")

		cfg := mockTestConfig()
		jsonOut := captureStdout(t, func() {
			if err := RunMerge(context.Background(), cfg, MergeOptions{
				Format:  "json",
				Runtime: RuntimeOptions{Provider: "mock"},
			}); err != nil {
				t.Fatalf("RunMerge(json): %v", err)
			}
		})
		if !strings.Contains(jsonOut, `"out_of_scope_files"`) {
			t.Fatalf("expected out-of-scope json fields, got %q", jsonOut)
		}
	})

	t.Run("merge apply success path", func(t *testing.T) {
		repo := initMergeConflictRepo(t)
		enterRepo(t, repo)
		t.Setenv("XGIT_NO_SPINNER", "1")
		t.Setenv("XGIT_MOCK_MERGE_MODE", "ours")

		cfg := mockTestConfig()
		if err := RunMerge(context.Background(), cfg, MergeOptions{
			AutoApply: true,
			Format:    "md",
			Runtime:   RuntimeOptions{Provider: "mock"},
		}); err != nil {
			t.Fatalf("RunMerge(md apply): %v", err)
		}
		conflicts, err := gitutil.ConflictedFiles()
		if err != nil {
			t.Fatalf("ConflictedFiles: %v", err)
		}
		if len(conflicts) != 0 {
			t.Fatalf("expected no remaining conflicts, got %v", conflicts)
		}
	})

	t.Run("rebase auto-resolve success", func(t *testing.T) {
		repo := initRebaseConflictRepo(t)
		enterRepo(t, repo)
		t.Setenv("XGIT_NO_SPINNER", "1")
		t.Setenv("XGIT_MOCK_MERGE_MODE", "ours")

		cfg := mockTestConfig()
		if err := RunRebase(context.Background(), cfg, RebaseOptions{
			Onto:        "main",
			AutoResolve: true,
			AutoApply:   true,
			Runtime:     RuntimeOptions{Provider: "mock"},
		}); err != nil {
			t.Fatalf("RunRebase: %v", err)
		}
		inProgress, err := gitutil.RebaseInProgress()
		if err != nil {
			t.Fatalf("RebaseInProgress: %v", err)
		}
		if inProgress {
			t.Fatalf("expected no in-progress rebase after RunRebase")
		}
	})
}

func TestRunPRSplitAndRepoOperations(t *testing.T) {
	repo := initGoCalcRepo(t)
	enterRepo(t, repo)
	t.Setenv("XGIT_NO_SPINNER", "1")

	runCmdWorkflow(t, repo, "git", "checkout", "-b", "prsplit-topic")
	writeFileForTest(t, filepath.Join(repo, "README.md"), "# Demo\n")
	runCmdWorkflow(t, repo, "git", "add", "README.md")
	runCmdWorkflow(t, repo, "git", "commit", "-m", "docs change")

	cfg := mockTestConfig()
	prOut := captureStdout(t, func() {
		if err := RunPRSplit(context.Background(), cfg, PRSplitOptions{
			Base:    "main",
			Apply:   true,
			Prefix:  "testsplit",
			Force:   true,
			Runtime: RuntimeOptions{Provider: "mock"},
		}); err != nil {
			t.Fatalf("RunPRSplit: %v", err)
		}
	})
	if !strings.Contains(prOut, "Created split branches:") {
		t.Fatalf("expected pr-split branch creation output, got %q", prOut)
	}

	writeFileForTest(t, filepath.Join(repo, "lib", "x.txt"), "split me\n")
	runCmdWorkflow(t, repo, "git", "add", "lib/x.txt")
	runCmdWorkflow(t, repo, "git", "commit", "-m", "add split dir")

	// Repo separate in same repository.
	if err := RunRepoSeparate(context.Background(), cfg, RepoSeparateOptions{
		Prefix: "lib",
		Branch: "split-branch",
	}); err != nil {
		t.Fatalf("RunRepoSeparate: %v", err)
	}

	// Repo merge from another local repository.
	other := initOtherRepoForSubtree(t)
	if err := RunRepoMerge(context.Background(), cfg, RepoMergeOptions{
		RepoURL: other,
		Prefix:  "vendor/other",
		Branch:  "main",
		Squash:  true,
	}); err != nil {
		t.Fatalf("RunRepoMerge: %v", err)
	}
	if _, err := gitutil.ReadFile(filepath.Join("vendor", "other", "other.txt")); err != nil {
		t.Fatalf("expected merged subtree file, got %v", err)
	}
}

func initMergeConflictRepo(t *testing.T) string {
	t.Helper()
	repo := t.TempDir()
	runCmdWorkflow(t, repo, "git", "init", "-b", "main")
	runCmdWorkflow(t, repo, "git", "config", "user.email", "test@example.com")
	runCmdWorkflow(t, repo, "git", "config", "user.name", "Test")

	writeFileForTest(t, filepath.Join(repo, "go.mod"), "module merge-demo\n\ngo 1.22\n")
	writeFileForTest(t, filepath.Join(repo, "conflict_demo.go"), `package calc

func MergeMode() string {
	return "base"
}
`)
	runCmdWorkflow(t, repo, "git", "add", ".")
	runCmdWorkflow(t, repo, "git", "commit", "-m", "base")

	runCmdWorkflow(t, repo, "git", "checkout", "-b", "merge-right")
	writeFileForTest(t, filepath.Join(repo, "conflict_demo.go"), `package calc

func MergeMode() string {
	return "right"
}
`)
	runCmdWorkflow(t, repo, "git", "add", "conflict_demo.go")
	runCmdWorkflow(t, repo, "git", "commit", "-m", "right")

	runCmdWorkflow(t, repo, "git", "checkout", "main")
	writeFileForTest(t, filepath.Join(repo, "conflict_demo.go"), `package calc

func MergeMode() string {
	return "left"
}
`)
	runCmdWorkflow(t, repo, "git", "add", "conflict_demo.go")
	runCmdWorkflow(t, repo, "git", "commit", "-m", "left")

	cmd := exec.Command("git", "merge", "merge-right")
	cmd.Dir = repo
	if out, err := cmd.CombinedOutput(); err == nil {
		t.Fatalf("expected merge conflict, got success: %s", string(out))
	}
	return repo
}

func initRebaseConflictRepo(t *testing.T) string {
	t.Helper()
	repo := t.TempDir()
	runCmdWorkflow(t, repo, "git", "init", "-b", "main")
	runCmdWorkflow(t, repo, "git", "config", "user.email", "test@example.com")
	runCmdWorkflow(t, repo, "git", "config", "user.name", "Test")

	writeFileForTest(t, filepath.Join(repo, "file.txt"), "base\n")
	runCmdWorkflow(t, repo, "git", "add", "file.txt")
	runCmdWorkflow(t, repo, "git", "commit", "-m", "base")

	runCmdWorkflow(t, repo, "git", "checkout", "-b", "topic")
	writeFileForTest(t, filepath.Join(repo, "file.txt"), "topic\n")
	runCmdWorkflow(t, repo, "git", "add", "file.txt")
	runCmdWorkflow(t, repo, "git", "commit", "-m", "topic change")

	runCmdWorkflow(t, repo, "git", "checkout", "main")
	writeFileForTest(t, filepath.Join(repo, "file.txt"), "main\n")
	runCmdWorkflow(t, repo, "git", "add", "file.txt")
	runCmdWorkflow(t, repo, "git", "commit", "-m", "main change")

	runCmdWorkflow(t, repo, "git", "checkout", "topic")
	return repo
}

func initOtherRepoForSubtree(t *testing.T) string {
	t.Helper()
	other := t.TempDir()
	runCmdWorkflow(t, other, "git", "init", "-b", "main")
	runCmdWorkflow(t, other, "git", "config", "user.email", "test@example.com")
	runCmdWorkflow(t, other, "git", "config", "user.name", "Test")
	writeFileForTest(t, filepath.Join(other, "other.txt"), "hello subtree\n")
	runCmdWorkflow(t, other, "git", "add", "other.txt")
	runCmdWorkflow(t, other, "git", "commit", "-m", "init other")
	return other
}
