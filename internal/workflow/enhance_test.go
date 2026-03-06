package workflow

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hjun1052/xgit/internal/gitutil"
)

func TestRunEnhanceNoDiffAndBaseDiffPath(t *testing.T) {
	t.Setenv("XGIT_NO_SPINNER", "1")

	t.Run("no diff returns error", func(t *testing.T) {
		repo := initGoCalcRepo(t)
		enterRepo(t, repo)

		cfg := mockTestConfig()
		err := RunEnhance(context.Background(), cfg, EnhanceOptions{
			Focus:   "all",
			Runtime: RuntimeOptions{Provider: "mock"},
		})
		if err == nil || !strings.Contains(err.Error(), "no diff to enhance") {
			t.Fatalf("expected no-diff error, got %v", err)
		}
	})

	t.Run("base diff path with committed change", func(t *testing.T) {
		repo := initGoCalcRepo(t)
		enterRepo(t, repo)

		writeFileForTest(t, filepath.Join(repo, "README.md"), "# docs change\n")
		runCmdWorkflow(t, repo, "git", "add", "README.md")
		runCmdWorkflow(t, repo, "git", "commit", "-m", "docs change")

		cfg := mockTestConfig()
		out := captureStdout(t, func() {
			if err := RunEnhance(context.Background(), cfg, EnhanceOptions{
				Base:    "HEAD~1",
				Focus:   "structure",
				Runtime: RuntimeOptions{Provider: "mock"},
			}); err != nil {
				t.Fatalf("RunEnhance(base diff): %v", err)
			}
		})
		if !strings.Contains(out, "Improvement ideas:") {
			t.Fatalf("expected enhance ideas output, got %q", out)
		}
	})
}

func TestRunEnhancePatchApplyAndWarningPaths(t *testing.T) {
	t.Setenv("XGIT_NO_SPINNER", "1")

	t.Run("auto-apply valid patch", func(t *testing.T) {
		repo := initGoCalcRepo(t)
		enterRepo(t, repo)
		t.Setenv("XGIT_MOCK_ENHANCE_MODE", "with-patch")

		writeFileForTest(t, filepath.Join(repo, "calc.go"), `package calc

func Add(a, b int) int {
	return a + b + 1
}
`)

		cfg := mockTestConfig()
		cfg.ValidationMode = "off"
		if err := RunEnhance(context.Background(), cfg, EnhanceOptions{
			Focus:     "readability",
			AutoApply: true,
			Runtime:   RuntimeOptions{Provider: "mock"},
		}); err != nil {
			t.Fatalf("RunEnhance(auto apply): %v", err)
		}

		content, err := gitutil.ReadFile("calc.go")
		if err != nil {
			t.Fatalf("ReadFile(calc.go): %v", err)
		}
		if strings.Contains(content, "+ 1") || strings.Contains(content, "+1") {
			t.Fatalf("expected enhanced patch to remove +1 regression, got:\n%s", content)
		}
	})

	t.Run("manual approval skips valid patch in non-interactive mode", func(t *testing.T) {
		repo := initGoCalcRepo(t)
		enterRepo(t, repo)
		t.Setenv("XGIT_MOCK_ENHANCE_MODE", "with-patch")

		writeFileForTest(t, filepath.Join(repo, "calc.go"), `package calc

func Add(a, b int) int {
	return a + b + 1
}
`)
		before, err := gitutil.ReadFile("calc.go")
		if err != nil {
			t.Fatalf("ReadFile(before): %v", err)
		}

		cfg := mockTestConfig()
		cfg.ValidationMode = "off"
		out := captureStdout(t, func() {
			if err := RunEnhance(context.Background(), cfg, EnhanceOptions{
				Focus:     "readability",
				AutoApply: false,
				Runtime:   RuntimeOptions{Provider: "mock"},
			}); err != nil {
				t.Fatalf("RunEnhance(manual skip): %v", err)
			}
		})
		if !strings.Contains(out, "Skipped patch apply.") {
			t.Fatalf("expected skip output, got %q", out)
		}
		after, err := gitutil.ReadFile("calc.go")
		if err != nil {
			t.Fatalf("ReadFile(after): %v", err)
		}
		if after != before {
			t.Fatalf("expected calc.go unchanged when patch apply is skipped")
		}
	})

	t.Run("invalid patch reports warning and keeps analysis only", func(t *testing.T) {
		repo := initGoCalcRepo(t)
		enterRepo(t, repo)
		t.Setenv("XGIT_MOCK_ENHANCE_MODE", "bad-patch")

		writeFileForTest(t, filepath.Join(repo, "calc.go"), `package calc

func Add(a, b int) int {
	return a + b + 2
}
`)

		cfg := mockTestConfig()
		out := captureStdout(t, func() {
			if err := RunEnhance(context.Background(), cfg, EnhanceOptions{
				Focus:   "all",
				Runtime: RuntimeOptions{Provider: "mock"},
			}); err != nil {
				t.Fatalf("RunEnhance(bad patch): %v", err)
			}
		})
		if !strings.Contains(out, "Skipping patch apply and keeping analysis output only.") {
			t.Fatalf("expected warning-only output, got %q", out)
		}
	})

	t.Run("validation failure after apply bubbles up", func(t *testing.T) {
		repo := initGoCalcRepo(t)
		enterRepo(t, repo)
		t.Setenv("XGIT_MOCK_ENHANCE_MODE", "with-patch")

		writeFileForTest(t, filepath.Join(repo, "calc.go"), `package calc

func Add(a, b int) int {
	return a + b + 1
}
`)

		cfg := mockTestConfig()
		cfg.ValidationMode = "auto-detect"
		cfg.TestCommand = "definitely-not-a-real-command-xyz"
		err := RunEnhance(context.Background(), cfg, EnhanceOptions{
			Focus:     "all",
			AutoApply: true,
			Runtime:   RuntimeOptions{Provider: "mock"},
		})
		if err == nil || !strings.Contains(err.Error(), "invalid command") {
			t.Fatalf("expected validation error after apply, got %v", err)
		}
	})
}
