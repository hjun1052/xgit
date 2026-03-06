package workflow

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	cfgpkg "github.com/hjun1052/xgit/internal/config"
)

func TestRunValidationIfEnabledOff(t *testing.T) {
	cfg := cfgpkg.Default()
	cfg.ValidationMode = "off"
	if err := runValidationIfEnabled(cfg); err != nil {
		t.Fatalf("expected nil for validation off, got %v", err)
	}
}

func TestRunValidationIfEnabledAutoDetectNoCommand(t *testing.T) {
	oldwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	tmp := t.TempDir()
	if err := os.Chdir(tmp); err != nil {
		t.Fatalf("chdir: %v", err)
	}
	t.Cleanup(func() { _ = os.Chdir(oldwd) })
	t.Setenv("XGIT_NO_SPINNER", "1")

	cfg := cfgpkg.Default()
	cfg.ValidationMode = "auto-detect"
	cfg.TestCommand = ""
	if err := runValidationIfEnabled(cfg); err != nil {
		t.Fatalf("expected nil when no test command can be detected, got %v", err)
	}
}

func TestRunValidationIfEnabledAutoDetectRunsTests(t *testing.T) {
	oldwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	tmp := t.TempDir()
	if err := os.Chdir(tmp); err != nil {
		t.Fatalf("chdir: %v", err)
	}
	t.Cleanup(func() { _ = os.Chdir(oldwd) })
	t.Setenv("XGIT_NO_SPINNER", "1")

	if err := os.WriteFile(filepath.Join(tmp, "go.mod"), []byte("module validation-test\n\ngo 1.22\n"), 0o644); err != nil {
		t.Fatalf("write go.mod: %v", err)
	}
	if err := os.WriteFile(filepath.Join(tmp, "a.go"), []byte("package validationtest\n\nfunc Add(a, b int) int { return a + b }\n"), 0o644); err != nil {
		t.Fatalf("write a.go: %v", err)
	}
	if err := os.WriteFile(filepath.Join(tmp, "a_test.go"), []byte("package validationtest\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) { if Add(1,2) != 3 { t.Fatal(\"bad\") } }\n"), 0o644); err != nil {
		t.Fatalf("write a_test.go: %v", err)
	}

	cfg := cfgpkg.Default()
	cfg.ValidationMode = "auto-detect"
	cfg.TestCommand = ""
	if err := runValidationIfEnabled(cfg); err != nil {
		t.Fatalf("expected go test auto-detect to pass, got %v", err)
	}
}

func TestRunValidationIfEnabledReturnsExecutionError(t *testing.T) {
	t.Setenv("XGIT_NO_SPINNER", "1")

	cfg := cfgpkg.Default()
	cfg.ValidationMode = "auto-detect"
	cfg.TestCommand = "definitely-not-a-real-command-xyz"

	err := runValidationIfEnabled(cfg)
	if err == nil {
		t.Fatalf("expected validation error for invalid command")
	}
	if !strings.Contains(err.Error(), "invalid command") {
		t.Fatalf("expected invalid command error, got %v", err)
	}
}
