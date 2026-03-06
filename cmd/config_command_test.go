package cmd

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"

	cfgpkg "github.com/hjun1052/xgit/internal/config"
)

func TestConfigSetCommandUpdatesConfig(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	mustExecRoot(t, "config", "set", "provider", "mock")
	mustExecRoot(t, "config", "set", "approval", "auto")
	mustExecRoot(t, "config", "set", "validation", "off")
	mustExecRoot(t, "config", "set", "allow-shell", "on")
	mustExecRoot(t, "config", "set", "prompt-redaction", "off")
	mustExecRoot(t, "config", "set", "test-command", "go test ./...")
	mustExecRoot(t, "config", "set", "provider-model", "mock", "mock-v2")
	mustExecRoot(t, "config", "set", "provider-endpoint", "mock", "http://localhost:8080")
	mustExecRoot(t, "config", "set", "provider-timeout", "mock", "15")
	mustExecRoot(t, "config", "set", "provider-binary", "codex-cli", "codex")
	mustExecRoot(t, "config", "set", "api-key-env", "openai", "OPENAI_API_KEY")

	cfg, err := cfgpkg.Load()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	if cfg.DefaultProvider != "mock" {
		t.Fatalf("expected default provider mock, got %q", cfg.DefaultProvider)
	}
	if cfg.ApprovalMode != "auto" {
		t.Fatalf("expected approval auto, got %q", cfg.ApprovalMode)
	}
	if cfg.ValidationMode != "off" {
		t.Fatalf("expected validation off, got %q", cfg.ValidationMode)
	}
	if !cfg.AllowShellCommands {
		t.Fatalf("expected allow-shell enabled")
	}
	if cfg.PromptRedaction {
		t.Fatalf("expected prompt redaction disabled")
	}
	if cfg.TestCommand != "go test ./..." {
		t.Fatalf("unexpected test command: %q", cfg.TestCommand)
	}
	if got := cfg.Provider("mock").Model; got != "mock-v2" {
		t.Fatalf("unexpected provider model: %q", got)
	}
	if got := cfg.Provider("mock").Endpoint; got != "http://localhost:8080" {
		t.Fatalf("unexpected provider endpoint: %q", got)
	}
	if got := cfg.Provider("mock").TimeoutSeconds; got != 15 {
		t.Fatalf("unexpected provider timeout: %d", got)
	}
	if got := cfg.Provider("codex-cli").BinaryPath; got != "codex" {
		t.Fatalf("unexpected provider binary path: %q", got)
	}
	if got := cfg.Provider("openai").APIKeyEnv; got != "OPENAI_API_KEY" {
		t.Fatalf("unexpected openai api key env: %q", got)
	}
}

func TestConfigShowCommandPrintsFields(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	mustExecRoot(t, "config", "set", "provider", "mock")
	out := mustExecRoot(t, "config", "show")
	if !strings.Contains(out, "default_provider = mock") {
		t.Fatalf("expected config show output to include default provider, got: %q", out)
	}
}

func TestConfigSetValidationErrors(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	if _, err := execRoot("config", "set", "provider", "nope"); err == nil || !strings.Contains(err.Error(), "unsupported provider") {
		t.Fatalf("expected unsupported provider error, got %v", err)
	}
	if _, err := execRoot("config", "set", "provider-timeout", "mock", "bad"); err == nil || !strings.Contains(err.Error(), "positive integer") {
		t.Fatalf("expected provider-timeout validation error, got %v", err)
	}
	if _, err := execRoot("config", "set", "allow-shell", "maybe"); err == nil || !strings.Contains(err.Error(), "allow-shell must be on or off") {
		t.Fatalf("expected allow-shell validation error, got %v", err)
	}
}

func execRoot(args ...string) (string, error) {
	root := NewRootCommand()
	root.SetArgs(args)
	var out bytes.Buffer
	stdout := os.Stdout
	stderr := os.Stderr
	r, w, err := os.Pipe()
	if err != nil {
		return "", err
	}
	os.Stdout = w
	os.Stderr = w

	done := make(chan string, 1)
	go func() {
		var buf bytes.Buffer
		_, _ = io.Copy(&buf, r)
		done <- buf.String()
	}()

	root.SetOut(w)
	root.SetErr(w)
	root.SilenceUsage = true
	root.SilenceErrors = true
	runErr := root.Execute()

	_ = w.Close()
	os.Stdout = stdout
	os.Stderr = stderr
	out.WriteString(<-done)
	_ = r.Close()

	return out.String(), runErr
}

func mustExecRoot(t *testing.T, args ...string) string {
	t.Helper()
	out, err := execRoot(args...)
	if err != nil {
		t.Fatalf("execute %v: %v\nout=%s", args, err, out)
	}
	return out
}

func TestPromptWithDefaultUsesDefaultForNonTTY(t *testing.T) {
	oldStdin := os.Stdin
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	os.Stdin = r
	t.Cleanup(func() {
		os.Stdin = oldStdin
		_ = r.Close()
	})
	_ = w.Close()

	if got := promptWithDefault("Provider", "mock"); got != "mock" {
		t.Fatalf("expected default value for non-tty input, got %q", got)
	}
}
