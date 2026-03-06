package workflow

import (
	"context"
	"strings"
	"testing"
)

func TestParsePRSplitPlan(t *testing.T) {
	raw := `{
  "summary": "split by concern",
  "splits": [
    {"name":"api","message":"feat: api updates","files":["api.go"],"rationale":"api changes"},
    {"name":"tests","message":"test: update tests","files":["api_test.go"],"rationale":"test changes"}
  ]
}`
	plan, err := parsePRSplitPlan(raw, []string{"api.go", "api_test.go"})
	if err != nil {
		t.Fatalf("parsePRSplitPlan failed: %v", err)
	}
	if len(plan.Splits) != 2 {
		t.Fatalf("expected 2 splits, got %d", len(plan.Splits))
	}
	if plan.Splits[0].Name == "" || len(plan.Splits[0].Files) == 0 {
		t.Fatalf("unexpected split content: %+v", plan.Splits[0])
	}
}

func TestParsePRSplitPlanAddsRemainingFiles(t *testing.T) {
	raw := `{"summary":"x","splits":[{"name":"api","message":"feat: api","files":["api.go"]}]}`
	plan, err := parsePRSplitPlan(raw, []string{"api.go", "util.go"})
	if err != nil {
		t.Fatalf("parsePRSplitPlan failed: %v", err)
	}
	if len(plan.Splits) != 2 {
		t.Fatalf("expected remaining-files split, got %d", len(plan.Splits))
	}
	if plan.Splits[1].Name != "remaining-files" {
		t.Fatalf("expected remaining-files split, got %s", plan.Splits[1].Name)
	}
}

func TestParsePRSplitPlanErrorCases(t *testing.T) {
	if _, err := parsePRSplitPlan("not-json", []string{"a.go"}); err == nil {
		t.Fatalf("expected invalid json error")
	}
	if _, err := parsePRSplitPlan(`{"summary":"x","splits":[]}`, []string{"a.go"}); err == nil {
		t.Fatalf("expected no splits error")
	}
	if _, err := parsePRSplitPlan(`{"splits":[{"name":"one","files":["a.go"]},{"name":"two","files":["a.go"]}]}`, []string{"a.go"}); err == nil {
		t.Fatalf("expected duplicate file split error")
	}
}

func TestRunPRSplitNoChangedFilesAndDirtyTreeGuards(t *testing.T) {
	t.Setenv("XGIT_NO_SPINNER", "1")

	t.Run("no changed files", func(t *testing.T) {
		repo := initGoCalcRepo(t)
		enterRepo(t, repo)

		cfg := mockTestConfig()
		err := RunPRSplit(context.Background(), cfg, PRSplitOptions{
			Base:    "main",
			Apply:   false,
			Runtime: RuntimeOptions{Provider: "mock"},
		})
		if err == nil || !strings.Contains(err.Error(), "no changed files") {
			t.Fatalf("expected no changed files error, got %v", err)
		}
	})

	t.Run("dirty tree blocks apply", func(t *testing.T) {
		repo := initGoCalcRepo(t)
		enterRepo(t, repo)

		writeFileForTest(t, "README.md", "# changed\n")
		runCmdWorkflow(t, repo, "git", "add", "README.md")
		runCmdWorkflow(t, repo, "git", "commit", "-m", "docs change")
		writeFileForTest(t, "untracked.txt", "dirty\n")

		cfg := mockTestConfig()
		err := RunPRSplit(context.Background(), cfg, PRSplitOptions{
			Base:    "HEAD~1",
			Apply:   true,
			Prefix:  "split",
			Runtime: RuntimeOptions{Provider: "mock"},
		})
		if err == nil || !strings.Contains(err.Error(), "requires a clean working tree") {
			t.Fatalf("expected clean tree guard error, got %v", err)
		}
	})
}

func TestRunPRSplitPlanOnlyMode(t *testing.T) {
	repo := initGoCalcRepo(t)
	enterRepo(t, repo)
	t.Setenv("XGIT_NO_SPINNER", "1")

	writeFileForTest(t, "README.md", "# changed\n")
	runCmdWorkflow(t, repo, "git", "add", "README.md")
	runCmdWorkflow(t, repo, "git", "commit", "-m", "docs change")

	cfg := mockTestConfig()
	out := captureStdout(t, func() {
		if err := RunPRSplit(context.Background(), cfg, PRSplitOptions{
			Base:    "HEAD~1",
			Apply:   false,
			Runtime: RuntimeOptions{Provider: "mock"},
		}); err != nil {
			t.Fatalf("RunPRSplit(plan-only): %v", err)
		}
	})
	if !strings.Contains(out, "Suggested split plan:") {
		t.Fatalf("expected split plan output, got %q", out)
	}
	if !strings.Contains(out, "Run with --apply to materialize split branches.") {
		t.Fatalf("expected plan-only guidance output, got %q", out)
	}
}
