package workflow

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hjun1052/xgit/internal/gitutil"
)

func TestRunHistDebugFormatValidation(t *testing.T) {
	repo := initGoCalcRepo(t)
	enterRepo(t, repo)
	t.Setenv("XGIT_NO_SPINNER", "1")

	cfg := mockTestConfig()
	err := RunHistDebug(context.Background(), cfg, HistDebugOptions{
		GoodRev:   "HEAD",
		BadRev:    "HEAD",
		TestCmd:   "go test ./...",
		Format:    "xml",
		Runtime:   RuntimeOptions{Provider: "mock"},
		AutoApply: false,
	})
	if err == nil || !strings.Contains(err.Error(), "format must be md or json") {
		t.Fatalf("expected format validation error, got %v", err)
	}
}

func TestRunHistDebugFlakyRetryFallbackAndJSONPatchReport(t *testing.T) {
	repo := initGoCalcRepo(t)
	enterRepo(t, repo)
	t.Setenv("XGIT_NO_SPINNER", "1")
	t.Setenv("XGIT_MOCK_HIST_MODE", "with-patch")

	// Introduce deterministic regression commit.
	writeFileForTest(t, filepath.Join(repo, "calc.go"), `package calc

func Add(a, b int) int {
	return a + b + 1
}
`)
	runCmdWorkflow(t, repo, "git", "add", "calc.go")
	runCmdWorkflow(t, repo, "git", "commit", "-m", "regression")

	cfg := mockTestConfig()
	cfg.AllowShellCommands = false
	cfg.ValidationMode = "off"

	out := captureStdout(t, func() {
		if err := RunHistDebug(context.Background(), cfg, HistDebugOptions{
			GoodRev:      "HEAD~1",
			BadRev:       "HEAD",
			TestCmd:      "go test ./...",
			Format:       "json",
			FlakyRetries: 3, // should be downgraded to 1 with warning when shell is off.
			AutoApply:    false,
			Runtime:      RuntimeOptions{Provider: "mock"},
		}); err != nil {
			t.Fatalf("RunHistDebug(json): %v", err)
		}
	})
	if !strings.Contains(out, `"patch_detected": true`) {
		t.Fatalf("expected patch_detected=true in json output, got %q", out)
	}
	if !strings.Contains(out, `"patch_applied": false`) {
		t.Fatalf("expected patch_applied=false in json output, got %q", out)
	}
}

func TestRunHistDebugAutoApplyPatch(t *testing.T) {
	repo := initGoCalcRepo(t)
	enterRepo(t, repo)
	t.Setenv("XGIT_NO_SPINNER", "1")
	t.Setenv("XGIT_MOCK_HIST_MODE", "with-patch")

	// Introduce deterministic regression commit.
	writeFileForTest(t, filepath.Join(repo, "calc.go"), `package calc

func Add(a, b int) int {
	return a + b + 1
}
`)
	runCmdWorkflow(t, repo, "git", "add", "calc.go")
	runCmdWorkflow(t, repo, "git", "commit", "-m", "regression")

	cfg := mockTestConfig()
	cfg.ValidationMode = "off"

	if err := RunHistDebug(context.Background(), cfg, HistDebugOptions{
		GoodRev:      "HEAD~1",
		BadRev:       "HEAD",
		TestCmd:      "go test ./...",
		Format:       "md",
		FlakyRetries: 1,
		AutoApply:    true,
		Runtime:      RuntimeOptions{Provider: "mock"},
	}); err != nil {
		t.Fatalf("RunHistDebug(auto apply): %v", err)
	}

	content, err := gitutil.ReadFile("calc.go")
	if err != nil {
		t.Fatalf("ReadFile(calc.go): %v", err)
	}
	if strings.Contains(content, "+ 1") || strings.Contains(content, "+1") {
		t.Fatalf("expected regression to be fixed in calc.go, got:\n%s", content)
	}

	runCmdWorkflow(t, repo, "go", "test", "./...")
}

func TestRunHistDebugJSONAutoApplyPatch(t *testing.T) {
	repo := initGoCalcRepo(t)
	enterRepo(t, repo)
	t.Setenv("XGIT_NO_SPINNER", "1")
	t.Setenv("XGIT_MOCK_HIST_MODE", "with-patch")

	writeFileForTest(t, filepath.Join(repo, "calc.go"), `package calc

func Add(a, b int) int {
	return a + b + 1
}
`)
	runCmdWorkflow(t, repo, "git", "add", "calc.go")
	runCmdWorkflow(t, repo, "git", "commit", "-m", "regression")

	cfg := mockTestConfig()
	cfg.ValidationMode = "off"

	out := captureStdout(t, func() {
		if err := RunHistDebug(context.Background(), cfg, HistDebugOptions{
			GoodRev:      "HEAD~1",
			BadRev:       "HEAD",
			TestCmd:      "go test ./...",
			Format:       "json",
			FlakyRetries: 1,
			AutoApply:    true,
			Runtime:      RuntimeOptions{Provider: "mock"},
		}); err != nil {
			t.Fatalf("RunHistDebug(json auto apply): %v", err)
		}
	})
	if !strings.Contains(out, `"patch_applied": true`) {
		t.Fatalf("expected patch_applied=true in json output, got %q", out)
	}
}

func TestRunHistDebugManualSkipAndPatchFailureFallback(t *testing.T) {
	t.Setenv("XGIT_NO_SPINNER", "1")
	t.Setenv("XGIT_MOCK_HIST_MODE", "with-patch")

	t.Run("manual skip when patch exists", func(t *testing.T) {
		repo := initGoCalcRepo(t)
		enterRepo(t, repo)

		writeFileForTest(t, filepath.Join(repo, "calc.go"), `package calc

func Add(a, b int) int {
	return a + b + 1
}
`)
		runCmdWorkflow(t, repo, "git", "add", "calc.go")
		runCmdWorkflow(t, repo, "git", "commit", "-m", "regression")

		cfg := mockTestConfig()
		cfg.ValidationMode = "off"

		out := captureStdout(t, func() {
			if err := RunHistDebug(context.Background(), cfg, HistDebugOptions{
				GoodRev:      "HEAD~1",
				BadRev:       "HEAD",
				TestCmd:      "go test ./...",
				Format:       "md",
				FlakyRetries: 1,
				AutoApply:    false,
				Runtime:      RuntimeOptions{Provider: "mock"},
			}); err != nil {
				t.Fatalf("RunHistDebug(manual skip): %v", err)
			}
		})
		if !strings.Contains(out, "Skipped patch apply.") {
			t.Fatalf("expected manual skip output, got %q", out)
		}
	})

	t.Run("patch mismatch falls back to analysis-only output", func(t *testing.T) {
		repo := initGoCalcRepo(t)
		enterRepo(t, repo)

		// Introduce a different regression shape so mock patch check fails.
		writeFileForTest(t, filepath.Join(repo, "calc.go"), `package calc

func Add(a, b int) int {
	return a + b + 2
}
`)
		runCmdWorkflow(t, repo, "git", "add", "calc.go")
		runCmdWorkflow(t, repo, "git", "commit", "-m", "different regression")

		cfg := mockTestConfig()
		cfg.ValidationMode = "off"
		if err := RunHistDebug(context.Background(), cfg, HistDebugOptions{
			GoodRev:      "HEAD~1",
			BadRev:       "HEAD",
			TestCmd:      "go test ./...",
			Format:       "md",
			FlakyRetries: 1,
			AutoApply:    true,
			Runtime:      RuntimeOptions{Provider: "mock"},
		}); err != nil {
			t.Fatalf("RunHistDebug(mismatch fallback): %v", err)
		}
	})
}
