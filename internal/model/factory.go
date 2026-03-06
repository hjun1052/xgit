package model

import (
	"fmt"
	"time"

	cfgpkg "github.com/hjun1052/xgit/internal/config"
	"github.com/hjun1052/xgit/internal/secrets"
)

func NewProvider(cfg *cfgpkg.Config, providerName string) (Provider, error) {
	if providerName == "" {
		providerName = cfg.DefaultProvider
	}
	pc := cfg.Provider(providerName)
	timeout := time.Duration(pc.TimeoutSeconds) * time.Second
	if timeout == 0 {
		timeout = 90 * time.Second
	}

	switch providerName {
	case "openai":
		key, err := secrets.GetAPIKey(cfg, providerName)
		if err != nil {
			return nil, err
		}
		return &OpenAIProvider{
			endpoint: pc.Endpoint,
			model:    withFallback(pc.Model, cfg.DefaultModel, "gpt-5-codex"),
			apiKey:   key,
			timeout:  timeout,
		}, nil
	case "claude":
		key, err := secrets.GetAPIKey(cfg, providerName)
		if err != nil {
			return nil, err
		}
		return &ClaudeProvider{
			endpoint: pc.Endpoint,
			model:    withFallback(pc.Model, "claude-sonnet-4-20250514"),
			apiKey:   key,
			timeout:  timeout,
		}, nil
	case "codex-cli":
		bin := withFallback(pc.BinaryPath, "codex")
		return &CodexCLIProvider{binary: bin, timeout: timeout}, nil
	case "ollama":
		return &OllamaProvider{
			endpoint: withFallback(pc.Endpoint, "http://localhost:11434/api/generate"),
			model:    withFallback(pc.Model, "qwen2.5-coder:14b"),
			timeout:  timeout,
		}, nil
	case "mock":
		return &MockProvider{}, nil
	default:
		return nil, fmt.Errorf("unsupported provider: %s", providerName)
	}
}

func withFallback(primary string, fallback ...string) string {
	if primary != "" {
		return primary
	}
	for _, candidate := range fallback {
		if candidate != "" {
			return candidate
		}
	}
	return ""
}
