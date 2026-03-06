package model

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	cfgpkg "github.com/hjun1052/xgit/internal/config"
)

func TestLiveOpenAIProvider(t *testing.T) {
	if os.Getenv("XGIT_RUN_LIVE_MODEL_TESTS") != "1" {
		t.Skip("set XGIT_RUN_LIVE_MODEL_TESTS=1 to run live provider tests")
	}
	if os.Getenv("OPENAI_API_KEY") == "" {
		t.Skip("OPENAI_API_KEY is not set")
	}

	cfg := cfgpkg.Default()
	provider, err := NewProvider(cfg, "openai")
	if err != nil {
		t.Fatalf("new provider: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	resp, err := provider.Generate(ctx, Request{
		Task:         "smoke",
		SystemPrompt: "Answer briefly.",
		UserPrompt:   "Reply with the single word: ok",
	})
	if err != nil {
		t.Fatalf("live openai request failed: %v", err)
	}
	if strings.TrimSpace(resp.Text) == "" {
		t.Fatalf("empty response")
	}
}

func TestLiveClaudeProvider(t *testing.T) {
	if os.Getenv("XGIT_RUN_LIVE_MODEL_TESTS") != "1" {
		t.Skip("set XGIT_RUN_LIVE_MODEL_TESTS=1 to run live provider tests")
	}
	if os.Getenv("ANTHROPIC_API_KEY") == "" {
		t.Skip("ANTHROPIC_API_KEY is not set")
	}

	cfg := cfgpkg.Default()
	provider, err := NewProvider(cfg, "claude")
	if err != nil {
		t.Fatalf("new provider: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	resp, err := provider.Generate(ctx, Request{
		Task:         "smoke",
		SystemPrompt: "Answer briefly.",
		UserPrompt:   "Reply with the single word: ok",
	})
	if err != nil {
		t.Fatalf("live claude request failed: %v", err)
	}
	if strings.TrimSpace(resp.Text) == "" {
		t.Fatalf("empty response")
	}
}
