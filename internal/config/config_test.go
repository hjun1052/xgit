package config

import (
	"os"
	"runtime"
	"slices"
	"strings"
	"testing"
)

func TestPrettyStringIncludesTestCommand(t *testing.T) {
	cfg := Default()
	cfg.TestCommand = "go test ./..."
	out := cfg.PrettyString()
	if !strings.Contains(out, "test_command = go test ./...") {
		t.Fatalf("expected test_command in output: %s", out)
	}
}

func TestPrettyStringIncludesAliases(t *testing.T) {
	cfg := Default()
	cfg.Aliases["ship"] = []string{"review --base main", "commit --apply"}
	out := cfg.PrettyString()
	if !strings.Contains(out, "[aliases]") {
		t.Fatalf("expected aliases section in output: %s", out)
	}
	if !strings.Contains(out, `ship = ["review --base main", "commit --apply"]`) {
		t.Fatalf("expected alias line in output: %s", out)
	}
}

func TestSupportedProviders(t *testing.T) {
	providers := SupportedProviders()
	if !slices.Contains(providers, "openai") || !slices.Contains(providers, "ollama") || !slices.Contains(providers, "mock") {
		t.Fatalf("expected openai/ollama/mock in supported providers: %v", providers)
	}
	if IsSupportedProvider("nope") {
		t.Fatalf("unexpected supported provider")
	}
}

func TestProviderSetProviderRoundTrip(t *testing.T) {
	cfg := &Config{}
	initial := cfg.Provider("missing")
	if initial != (ProviderConfig{}) {
		t.Fatalf("expected zero-value provider config for missing key, got %#v", initial)
	}

	want := ProviderConfig{
		Model:          "gpt-test",
		Endpoint:       "https://example.test",
		TimeoutSeconds: 42,
		APIKeyEnv:      "TEST_KEY",
		BinaryPath:     "codex",
	}
	cfg.SetProvider("custom", want)
	got := cfg.Provider("custom")
	if got != want {
		t.Fatalf("provider round-trip mismatch: got=%#v want=%#v", got, want)
	}
}

func TestDefaultSecurityFlags(t *testing.T) {
	cfg := Default()
	if cfg.AllowShellCommands {
		t.Fatalf("expected allow shell commands disabled by default")
	}
	if !cfg.PromptRedaction {
		t.Fatalf("expected prompt redaction enabled by default")
	}
}

func TestSaveLoadRoundTrip(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	cfg := Default()
	cfg.DefaultProvider = "mock"
	cfg.TestCommand = "go test ./..."

	if err := Save(cfg); err != nil {
		t.Fatalf("save: %v", err)
	}
	loaded, err := Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if loaded.DefaultProvider != "mock" {
		t.Fatalf("expected provider mock, got %q", loaded.DefaultProvider)
	}
	if loaded.TestCommand != "go test ./..." {
		t.Fatalf("expected test command round-trip, got %q", loaded.TestCommand)
	}
}

func TestSaveUsesSecurePermissionsUnix(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("permission bits are platform-specific on windows")
	}
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	if err := Save(Default()); err != nil {
		t.Fatalf("save: %v", err)
	}

	path, err := ConfigPath()
	if err != nil {
		t.Fatalf("config path: %v", err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat config file: %v", err)
	}
	if got := info.Mode().Perm(); got&0o077 != 0 {
		t.Fatalf("expected no group/other permissions, got %o", got)
	}

	dir, err := ConfigDir()
	if err != nil {
		t.Fatalf("config dir: %v", err)
	}
	dirInfo, err := os.Stat(dir)
	if err != nil {
		t.Fatalf("stat config dir: %v", err)
	}
	if got := dirInfo.Mode().Perm(); got&0o077 != 0 {
		t.Fatalf("expected private config dir permissions, got %o", got)
	}
}
