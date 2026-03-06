package workflow

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hjun1052/xgit/internal/validation"
)

func TestRunTestFixNoCommandDetected(t *testing.T) {
	repo := t.TempDir()
	runCmdWorkflow(t, repo, "git", "init", "-b", "main")
	runCmdWorkflow(t, repo, "git", "config", "user.email", "test@example.com")
	runCmdWorkflow(t, repo, "git", "config", "user.name", "Test")
	writeFileForTest(t, filepath.Join(repo, "notes.txt"), "no manifests here\n")
	runCmdWorkflow(t, repo, "git", "add", ".")
	runCmdWorkflow(t, repo, "git", "commit", "-m", "init")
	enterRepo(t, repo)
	t.Setenv("XGIT_NO_SPINNER", "1")

	cfg := mockTestConfig()
	cfg.TestCommand = ""
	err := RunTestFix(context.Background(), cfg, TestFixOptions{
		Runtime: RuntimeOptions{Provider: "mock"},
	})
	if err == nil || !strings.Contains(err.Error(), "no test command found") {
		t.Fatalf("expected no test command error, got %v", err)
	}
}

func TestRunTestFixValidationErrorsAndPassingPath(t *testing.T) {
	repo := initGoCalcRepo(t)
	enterRepo(t, repo)
	t.Setenv("XGIT_NO_SPINNER", "1")

	cfg := mockTestConfig()
	cfg.AllowShellCommands = false

	err := RunTestFix(context.Background(), cfg, TestFixOptions{
		TestCmd: "go test ./... && echo done",
		Runtime: RuntimeOptions{Provider: "mock"},
	})
	if !errors.Is(err, validation.ErrShellExecutionRequired) {
		t.Fatalf("expected shell-required error, got %v", err)
	}

	err = RunTestFix(context.Background(), cfg, TestFixOptions{
		TestCmd: "definitely-not-a-real-command-xyz",
		Runtime: RuntimeOptions{Provider: "mock"},
	})
	if !errors.Is(err, validation.ErrInvalidCommand) {
		t.Fatalf("expected invalid command error, got %v", err)
	}

	out := captureStdout(t, func() {
		if err := RunTestFix(context.Background(), cfg, TestFixOptions{
			TestCmd: "go test ./...",
			Runtime: RuntimeOptions{Provider: "mock"},
		}); err != nil {
			t.Fatalf("RunTestFix(passing): %v", err)
		}
	})
	if !strings.Contains(out, "Tests already passing. No fix required.") {
		t.Fatalf("expected passing-tests output, got %q", out)
	}
}

func TestRunTestFixManualApprovalSkipsPatchApply(t *testing.T) {
	repo := initGoCalcRepo(t)
	enterRepo(t, repo)
	t.Setenv("XGIT_NO_SPINNER", "1")

	// Introduce regression so tests fail and test-fix patch is generated.
	writeFileForTest(t, filepath.Join(repo, "calc.go"), `package calc

func Add(a, b int) int {
	return a + b + 1
}
`)

	cfg := mockTestConfig()
	cfg.ApprovalMode = "manual"
	cfg.ValidationMode = "off"

	before, err := os.ReadFile(filepath.Join(repo, "calc.go"))
	if err != nil {
		t.Fatalf("read before: %v", err)
	}

	out := captureStdout(t, func() {
		if err := RunTestFix(context.Background(), cfg, TestFixOptions{
			TestCmd:   "go test ./...",
			AutoApply: false,
			Runtime:   RuntimeOptions{Provider: "mock"},
		}); err != nil {
			t.Fatalf("RunTestFix(manual skip): %v", err)
		}
	})
	if !strings.Contains(out, "Skipped patch apply.") {
		t.Fatalf("expected manual skip output, got %q", out)
	}

	after, err := os.ReadFile(filepath.Join(repo, "calc.go"))
	if err != nil {
		t.Fatalf("read after: %v", err)
	}
	if string(before) != string(after) {
		t.Fatalf("expected calc.go unchanged when patch apply is skipped")
	}
}

func TestRunDocManualSkipAndDefaultWritePath(t *testing.T) {
	t.Setenv("XGIT_NO_SPINNER", "1")

	t.Run("manual approval skip", func(t *testing.T) {
		repo := initGoCalcRepo(t)
		enterRepo(t, repo)

		cfg := mockTestConfig()
		cfg.ApprovalMode = "manual"

		out := captureStdout(t, func() {
			if err := RunDoc(context.Background(), cfg, DocOptions{
				WriteToFile: true,
				Path:        "DOC.md",
				Runtime:     RuntimeOptions{Provider: "mock"},
			}); err != nil {
				t.Fatalf("RunDoc(manual skip): %v", err)
			}
		})
		if !strings.Contains(out, "Skipped writing documentation.") {
			t.Fatalf("expected skip output, got %q", out)
		}
		if _, err := os.Stat(filepath.Join(repo, "DOC.md")); !os.IsNotExist(err) {
			t.Fatalf("expected DOC.md not to be written when skipped")
		}
	})

	t.Run("default README path write", func(t *testing.T) {
		repo := initGoCalcRepo(t)
		enterRepo(t, repo)

		cfg := mockTestConfig()
		cfg.ApprovalMode = "auto"

		if err := RunDoc(context.Background(), cfg, DocOptions{
			WriteToFile: true,
			Path:        "",
			Runtime:     RuntimeOptions{Provider: "mock"},
		}); err != nil {
			t.Fatalf("RunDoc(default write): %v", err)
		}

		b, err := os.ReadFile(filepath.Join(repo, "README.md"))
		if err != nil {
			t.Fatalf("read README.md: %v", err)
		}
		if !strings.Contains(string(b), "# Mock README") {
			t.Fatalf("expected generated README content, got %q", string(b))
		}
	})
}
