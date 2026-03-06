package secrets

import (
	"errors"
	"fmt"
	"os"

	cfgpkg "github.com/hjun1052/xgit/internal/config"
	"github.com/zalando/go-keyring"
)

const serviceName = "xgit"

func SetAPIKey(provider, key string) error {
	if provider == "" {
		return fmt.Errorf("provider is required")
	}
	if key == "" {
		return fmt.Errorf("key is empty")
	}
	if err := keyring.Set(serviceName, provider, key); err != nil {
		return fmt.Errorf("failed to store api key in OS keyring: %w (fallback: set provider env var in shell)", err)
	}
	return nil
}

func GetAPIKey(cfg *cfgpkg.Config, provider string) (string, error) {
	pc := cfg.Provider(provider)
	if env := pc.APIKeyEnv; env != "" {
		if value := os.Getenv(env); value != "" {
			return value, nil
		}
	}

	key, err := keyring.Get(serviceName, provider)
	if err == nil {
		return key, nil
	}
	if !errors.Is(err, keyring.ErrNotFound) {
		return "", fmt.Errorf("failed to read keyring for provider %q: %w (fallback: set %s in environment)", provider, err, pc.APIKeyEnv)
	}
	return "", fmt.Errorf("api key for provider %q not found (env %q or keyring)", provider, pc.APIKeyEnv)
}

func APIKeyStatus(cfg *cfgpkg.Config, provider string) (source string, ok bool) {
	pc := cfg.Provider(provider)
	if env := pc.APIKeyEnv; env != "" {
		if value := os.Getenv(env); value != "" {
			return "env:" + env, true
		}
	}
	if _, err := keyring.Get(serviceName, provider); err == nil {
		return "keyring", true
	}
	return "", false
}
