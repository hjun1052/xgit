package secrets

import (
	"errors"
	"strings"
	"testing"

	cfgpkg "github.com/hjun1052/xgit/internal/config"
	"github.com/zalando/go-keyring"
)

func TestSetAPIKeyValidation(t *testing.T) {
	if err := SetAPIKey("", "dummy"); err == nil || !strings.Contains(err.Error(), "provider is required") {
		t.Fatalf("expected provider validation error, got %v", err)
	}
	if err := SetAPIKey("openai", ""); err == nil || !strings.Contains(err.Error(), "key is empty") {
		t.Fatalf("expected key validation error, got %v", err)
	}
}

func TestSetAndGetAPIKeyFromKeyring(t *testing.T) {
	keyring.MockInit()
	t.Cleanup(keyring.MockInit)

	cfg := cfgpkg.Default()
	pc := cfg.Provider("openai")
	pc.APIKeyEnv = "TEST_OPENAI_ENV"
	cfg.SetProvider("openai", pc)
	t.Setenv("TEST_OPENAI_ENV", "")

	if err := SetAPIKey("openai", "from-keyring"); err != nil {
		t.Fatalf("SetAPIKey failed: %v", err)
	}
	got, err := GetAPIKey(cfg, "openai")
	if err != nil {
		t.Fatalf("GetAPIKey failed: %v", err)
	}
	if got != "from-keyring" {
		t.Fatalf("expected keyring value, got %q", got)
	}
}

func TestGetAPIKeyUsesEnvBeforeKeyring(t *testing.T) {
	keyring.MockInitWithError(errors.New("backend down"))
	t.Cleanup(keyring.MockInit)

	cfg := cfgpkg.Default()
	pc := cfg.Provider("openai")
	pc.APIKeyEnv = "TEST_OPENAI_ENV"
	cfg.SetProvider("openai", pc)
	t.Setenv("TEST_OPENAI_ENV", "from-env")

	got, err := GetAPIKey(cfg, "openai")
	if err != nil {
		t.Fatalf("expected env key without keyring access, got %v", err)
	}
	if got != "from-env" {
		t.Fatalf("expected env key, got %q", got)
	}
}

func TestAPIKeyStatusFromEnv(t *testing.T) {
	cfg := cfgpkg.Default()
	cfg.Provider("openai")
	t.Setenv("OPENAI_API_KEY", "dummy")

	src, ok := APIKeyStatus(cfg, "openai")
	if !ok {
		t.Fatalf("expected API key status ok")
	}
	if src != "env:OPENAI_API_KEY" {
		t.Fatalf("unexpected source: %s", src)
	}
}

func TestGetAPIKeyKeyringBackendError(t *testing.T) {
	cfg := cfgpkg.Default()
	pc := cfg.Provider("openai")
	pc.APIKeyEnv = "XGIT_MISSING_ENV"
	cfg.SetProvider("openai", pc)
	t.Setenv("XGIT_MISSING_ENV", "")

	keyring.MockInitWithError(errors.New("backend unavailable"))
	t.Cleanup(keyring.MockInit)

	_, err := GetAPIKey(cfg, "openai")
	if err == nil {
		t.Fatalf("expected keyring backend error")
	}
	if !strings.Contains(err.Error(), "failed to read keyring") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestGetAPIKeyNotFoundError(t *testing.T) {
	keyring.MockInit()
	t.Cleanup(keyring.MockInit)

	cfg := cfgpkg.Default()
	pc := cfg.Provider("openai")
	pc.APIKeyEnv = "XGIT_MISSING_ENV"
	cfg.SetProvider("openai", pc)
	t.Setenv("XGIT_MISSING_ENV", "")

	_, err := GetAPIKey(cfg, "openai")
	if err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("expected not-found error, got %v", err)
	}
}

func TestAPIKeyStatusFromKeyringAndMissing(t *testing.T) {
	keyring.MockInit()
	t.Cleanup(keyring.MockInit)

	cfg := cfgpkg.Default()
	pc := cfg.Provider("openai")
	pc.APIKeyEnv = "XGIT_MISSING_ENV"
	cfg.SetProvider("openai", pc)
	t.Setenv("XGIT_MISSING_ENV", "")

	okSrc, ok := APIKeyStatus(cfg, "openai")
	if ok || okSrc != "" {
		t.Fatalf("expected missing API key status, got source=%q ok=%v", okSrc, ok)
	}

	if err := SetAPIKey("openai", "k"); err != nil {
		t.Fatalf("SetAPIKey failed: %v", err)
	}
	src, ok := APIKeyStatus(cfg, "openai")
	if !ok || src != "keyring" {
		t.Fatalf("expected keyring status, got source=%q ok=%v", src, ok)
	}
}

func TestSetAPIKeyWrapsKeyringError(t *testing.T) {
	keyring.MockInitWithError(errors.New("write failed"))
	t.Cleanup(keyring.MockInit)

	err := SetAPIKey("openai", "dummy")
	if err == nil {
		t.Fatalf("expected set api key error")
	}
	if !strings.Contains(err.Error(), "fallback") {
		t.Fatalf("expected fallback hint in error, got: %v", err)
	}
}
