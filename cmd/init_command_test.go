package cmd

import (
	"fmt"
	"os"
	"strings"
	"testing"

	cfgpkg "github.com/hjun1052/xgit/internal/config"
)

func TestInitWizardRejectsNonInteractive(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	_, err := execRoot("init", "--wizard", "--non-interactive")
	if err == nil || !strings.Contains(err.Error(), "--wizard cannot be used with --non-interactive") {
		t.Fatalf("expected wizard/non-interactive validation error, got %v", err)
	}
}

func TestInitWizardUsesDetectedOpenAICredentials(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	withInteractiveWizardInput(t, "\n\n\nn\n", func() {
		withInitWizardMocks(t,
			func(cfg *cfgpkg.Config, provider string) (string, bool) {
				if provider == "openai" {
					return "env:OPENAI_API_KEY", true
				}
				return "", false
			},
			func(string) (string, error) {
				return "", fmt.Errorf("not found")
			},
		)

		out := mustExecRoot(t, "init", "--wizard")
		cfg, err := cfgpkg.Load()
		if err != nil {
			t.Fatalf("load config: %v", err)
		}
		if cfg.DefaultProvider != "openai" {
			t.Fatalf("expected default provider openai, got %q", cfg.DefaultProvider)
		}
		if !strings.Contains(out, "Detected existing openai credentials (env:OPENAI_API_KEY).") {
			t.Fatalf("expected detected credentials output, got %q", out)
		}
		if !strings.Contains(out, "ready=yes") {
			t.Fatalf("expected ready=yes in output, got %q", out)
		}
	})
}

func TestInitWizardConfiguresCodexCLIAndNextStep(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	withInteractiveWizardInput(t, "2\n2\n2\ny\ngo test ./...\n", func() {
		withInitWizardMocks(t,
			func(*cfgpkg.Config, string) (string, bool) { return "", false },
			func(string) (string, error) { return "", fmt.Errorf("not found") },
		)

		out := mustExecRoot(t, "init", "--wizard")
		cfg, err := cfgpkg.Load()
		if err != nil {
			t.Fatalf("load config: %v", err)
		}
		if cfg.DefaultProvider != "codex-cli" {
			t.Fatalf("expected default provider codex-cli, got %q", cfg.DefaultProvider)
		}
		if cfg.ApprovalMode != "auto" {
			t.Fatalf("expected approval auto, got %q", cfg.ApprovalMode)
		}
		if cfg.ValidationMode != "off" {
			t.Fatalf("expected validation off, got %q", cfg.ValidationMode)
		}
		if cfg.TestCommand != "go test ./..." {
			t.Fatalf("unexpected test command: %q", cfg.TestCommand)
		}
		if !strings.Contains(out, "ready=no") {
			t.Fatalf("expected ready=no in output, got %q", out)
		}
		if !strings.Contains(out, "install `codex`") {
			t.Fatalf("expected codex next step in output, got %q", out)
		}
	})
}

func TestInitWizardPrefersDetectedCodexCLI(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	withInteractiveWizardInput(t, "\n\n\nn\n", func() {
		withInitWizardMocks(t,
			func(*cfgpkg.Config, string) (string, bool) { return "", false },
			func(file string) (string, error) {
				if file == "codex" {
					return "/tmp/codex", nil
				}
				return "", fmt.Errorf("not found")
			},
		)

		out := mustExecRoot(t, "init", "--wizard")
		cfg, err := cfgpkg.Load()
		if err != nil {
			t.Fatalf("load config: %v", err)
		}
		if cfg.DefaultProvider != "codex-cli" {
			t.Fatalf("expected default provider codex-cli from detection, got %q", cfg.DefaultProvider)
		}
		if !strings.Contains(out, "ready=yes") {
			t.Fatalf("expected ready=yes in output, got %q", out)
		}
	})
}

func withInteractiveWizardInput(t *testing.T, input string, fn func()) {
	t.Helper()
	oldStdin := os.Stdin
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	if _, err := w.WriteString(input); err != nil {
		t.Fatalf("write prompt input: %v", err)
	}
	if err := w.Close(); err != nil {
		t.Fatalf("close prompt writer: %v", err)
	}
	os.Stdin = r
	resetPromptReaderState()

	oldCheck := promptInputCheck
	promptInputCheck = func() (bool, error) { return true, nil }

	t.Cleanup(func() {
		promptInputCheck = oldCheck
		os.Stdin = oldStdin
		resetPromptReaderState()
		_ = r.Close()
	})

	fn()
}

func withInitWizardMocks(t *testing.T, status func(*cfgpkg.Config, string) (string, bool), lookPath func(string) (string, error)) {
	t.Helper()
	oldStatus := apiKeyStatus
	oldLookup := lookupPath
	apiKeyStatus = status
	lookupPath = lookPath
	t.Cleanup(func() {
		apiKeyStatus = oldStatus
		lookupPath = oldLookup
	})
}

func resetPromptReaderState() {
	promptReaderMu.Lock()
	defer promptReaderMu.Unlock()
	cachedPromptReader = nil
	cachedPromptSource = nil
}
