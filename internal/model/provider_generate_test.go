package model

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	cfgpkg "github.com/hjun1052/xgit/internal/config"
)

func TestOpenAIProviderGenerateSuccess(t *testing.T) {
	var gotAuth string
	var gotPayload map[string]any

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		defer r.Body.Close()
		_ = json.NewDecoder(r.Body).Decode(&gotPayload)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"output_text":"ok-openai"}`))
	}))
	defer srv.Close()

	p := &OpenAIProvider{
		endpoint: srv.URL,
		model:    "gpt-test",
		apiKey:   "test-key",
		timeout:  5 * time.Second,
	}
	resp, err := p.Generate(context.Background(), Request{
		SystemPrompt: "sys",
		UserPrompt:   "user",
	})
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}
	if resp.Text != "ok-openai" {
		t.Fatalf("unexpected response text: %q", resp.Text)
	}
	if gotAuth != "Bearer test-key" {
		t.Fatalf("unexpected auth header: %q", gotAuth)
	}
	if gotPayload["model"] != "gpt-test" {
		t.Fatalf("unexpected model in payload: %#v", gotPayload["model"])
	}
	if gotPayload["instructions"] != "sys" {
		t.Fatalf("expected instructions field, got %#v", gotPayload["instructions"])
	}
	if gotPayload["input"] != "user" {
		t.Fatalf("expected input field, got %#v", gotPayload["input"])
	}
}

func TestOpenAIProviderGenerateErrors(t *testing.T) {
	t.Run("http error status", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "bad request", http.StatusBadRequest)
		}))
		defer srv.Close()

		p := &OpenAIProvider{endpoint: srv.URL, model: "x", apiKey: "k", timeout: 5 * time.Second}
		_, err := p.Generate(context.Background(), Request{UserPrompt: "u"})
		if err == nil || !strings.Contains(err.Error(), "openai error (400)") {
			t.Fatalf("expected openai status error, got %v", err)
		}
	})

	t.Run("empty response", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"output_text":""}`))
		}))
		defer srv.Close()

		p := &OpenAIProvider{endpoint: srv.URL, model: "x", apiKey: "k", timeout: 5 * time.Second}
		_, err := p.Generate(context.Background(), Request{UserPrompt: "u"})
		if err == nil || !strings.Contains(err.Error(), "empty response") {
			t.Fatalf("expected openai empty response error, got %v", err)
		}
	})
}

func TestClaudeProviderGenerateSuccessAndErrors(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		var gotAPIKey string
		var gotVersion string
		var gotPayload map[string]any

		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			gotAPIKey = r.Header.Get("x-api-key")
			gotVersion = r.Header.Get("anthropic-version")
			defer r.Body.Close()
			_ = json.NewDecoder(r.Body).Decode(&gotPayload)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"content":[{"type":"text","text":"ok-claude"}]}`))
		}))
		defer srv.Close()

		p := &ClaudeProvider{endpoint: srv.URL, model: "claude-test", apiKey: "k-claude", timeout: 5 * time.Second}
		resp, err := p.Generate(context.Background(), Request{
			SystemPrompt: "sys",
			UserPrompt:   "user",
		})
		if err != nil {
			t.Fatalf("Generate failed: %v", err)
		}
		if resp.Text != "ok-claude" {
			t.Fatalf("unexpected response text: %q", resp.Text)
		}
		if gotAPIKey != "k-claude" {
			t.Fatalf("unexpected x-api-key: %q", gotAPIKey)
		}
		if gotVersion != "2023-06-01" {
			t.Fatalf("unexpected anthropic-version: %q", gotVersion)
		}
		if gotPayload["model"] != "claude-test" {
			t.Fatalf("unexpected model in payload: %#v", gotPayload["model"])
		}
		if gotPayload["system"] != "sys" {
			t.Fatalf("expected system field, got %#v", gotPayload["system"])
		}
	})

	t.Run("http error", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "boom", http.StatusTooManyRequests)
		}))
		defer srv.Close()
		p := &ClaudeProvider{endpoint: srv.URL, model: "x", apiKey: "k", timeout: 5 * time.Second}
		_, err := p.Generate(context.Background(), Request{UserPrompt: "u"})
		if err == nil || !strings.Contains(err.Error(), "claude error (429)") {
			t.Fatalf("expected claude status error, got %v", err)
		}
	})

	t.Run("empty content", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"content":[]}`))
		}))
		defer srv.Close()
		p := &ClaudeProvider{endpoint: srv.URL, model: "x", apiKey: "k", timeout: 5 * time.Second}
		_, err := p.Generate(context.Background(), Request{UserPrompt: "u"})
		if err == nil || !strings.Contains(err.Error(), "empty content") {
			t.Fatalf("expected claude empty-content error, got %v", err)
		}
	})
}

func TestOllamaProviderGenerateSuccessAndErrors(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		var gotPayload map[string]any
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			_ = json.NewDecoder(r.Body).Decode(&gotPayload)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"response":"ok-ollama"}`))
		}))
		defer srv.Close()

		p := &OllamaProvider{endpoint: srv.URL, model: "ollama-test", timeout: 5 * time.Second}
		resp, err := p.Generate(context.Background(), Request{
			SystemPrompt: "sys",
			UserPrompt:   "user",
		})
		if err != nil {
			t.Fatalf("Generate failed: %v", err)
		}
		if resp.Text != "ok-ollama" {
			t.Fatalf("unexpected response text: %q", resp.Text)
		}
		if gotPayload["model"] != "ollama-test" {
			t.Fatalf("unexpected model in payload: %#v", gotPayload["model"])
		}
		if gotPayload["prompt"] != "sys\n\nuser" {
			t.Fatalf("unexpected prompt composition: %#v", gotPayload["prompt"])
		}
	})

	t.Run("http error", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "bad", http.StatusBadGateway)
		}))
		defer srv.Close()
		p := &OllamaProvider{endpoint: srv.URL, model: "x", timeout: 5 * time.Second}
		_, err := p.Generate(context.Background(), Request{UserPrompt: "u"})
		if err == nil || !strings.Contains(err.Error(), "ollama error (502)") {
			t.Fatalf("expected ollama status error, got %v", err)
		}
	})

	t.Run("empty response", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"response":""}`))
		}))
		defer srv.Close()
		p := &OllamaProvider{endpoint: srv.URL, model: "x", timeout: 5 * time.Second}
		_, err := p.Generate(context.Background(), Request{UserPrompt: "u"})
		if err == nil || !strings.Contains(err.Error(), "empty response") {
			t.Fatalf("expected ollama empty response error, got %v", err)
		}
	})
}

func TestCodexCLIProviderGeneratePaths(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("script-based codex shim is unix-only")
	}

	t.Run("uses output file when available", func(t *testing.T) {
		bin := writeCodexShim(t, `#!/usr/bin/env sh
out=""
while [ $# -gt 0 ]; do
  if [ "$1" = "--output-last-message" ]; then
    out="$2"
    shift 2
    continue
  fi
  shift
done
printf "from-file" > "$out"
printf '{"output_last_message":"from-jsonl"}\n'
`)

		p := &CodexCLIProvider{binary: bin, timeout: 5 * time.Second}
		resp, err := p.Generate(context.Background(), Request{
			SystemPrompt: "sys",
			UserPrompt:   "user",
		})
		if err != nil {
			t.Fatalf("Generate failed: %v", err)
		}
		if resp.Text != "from-file" {
			t.Fatalf("expected file output priority, got %q", resp.Text)
		}
	})

	t.Run("falls back to jsonl", func(t *testing.T) {
		bin := writeCodexShim(t, `#!/usr/bin/env sh
printf '{"output_last_message":"from-jsonl"}\n'
`)
		p := &CodexCLIProvider{binary: bin, timeout: 5 * time.Second}
		resp, err := p.Generate(context.Background(), Request{UserPrompt: "u"})
		if err != nil {
			t.Fatalf("Generate failed: %v", err)
		}
		if resp.Text != "from-jsonl" {
			t.Fatalf("expected jsonl fallback, got %q", resp.Text)
		}
	})

	t.Run("falls back to plain stdout", func(t *testing.T) {
		bin := writeCodexShim(t, `#!/usr/bin/env sh
printf 'plain text output\n'
`)
		p := &CodexCLIProvider{binary: bin, timeout: 5 * time.Second}
		resp, err := p.Generate(context.Background(), Request{UserPrompt: "u"})
		if err != nil {
			t.Fatalf("Generate failed: %v", err)
		}
		if resp.Text != "plain text output" {
			t.Fatalf("expected stdout fallback, got %q", resp.Text)
		}
	})

	t.Run("returns execution error", func(t *testing.T) {
		bin := writeCodexShim(t, `#!/usr/bin/env sh
echo "boom" >&2
exit 23
`)
		p := &CodexCLIProvider{binary: bin, timeout: 5 * time.Second}
		_, err := p.Generate(context.Background(), Request{UserPrompt: "u"})
		if err == nil || !strings.Contains(err.Error(), "codex cli failed") {
			t.Fatalf("expected codex cli failure, got %v", err)
		}
	})
}

func writeCodexShim(t *testing.T, script string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "codex-shim")
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatalf("write codex shim: %v", err)
	}
	return path
}

func TestProviderNameMethods(t *testing.T) {
	tests := []struct {
		name string
		p    Provider
	}{
		{"openai", &OpenAIProvider{}},
		{"claude", &ClaudeProvider{}},
		{"ollama", &OllamaProvider{}},
		{"codex-cli", &CodexCLIProvider{}},
		{"mock", &MockProvider{}},
	}
	for _, tc := range tests {
		if got := tc.p.Name(); got != tc.name {
			t.Fatalf("expected provider name %q, got %q", tc.name, got)
		}
	}
}

func TestFactoryAdditionalPaths(t *testing.T) {
	cfg := defaultConfigForFactoryTests()

	t.Run("openai from env", func(t *testing.T) {
		t.Setenv("TEST_OPENAI_KEY", "openai-secret")
		p, err := NewProvider(cfg, "openai")
		if err != nil {
			t.Fatalf("NewProvider(openai): %v", err)
		}
		op, ok := p.(*OpenAIProvider)
		if !ok {
			t.Fatalf("expected *OpenAIProvider, got %T", p)
		}
		if op.apiKey != "openai-secret" {
			t.Fatalf("expected openai api key from env, got %q", op.apiKey)
		}
	})

	t.Run("claude from env", func(t *testing.T) {
		t.Setenv("TEST_CLAUDE_KEY", "claude-secret")
		p, err := NewProvider(cfg, "claude")
		if err != nil {
			t.Fatalf("NewProvider(claude): %v", err)
		}
		cp, ok := p.(*ClaudeProvider)
		if !ok {
			t.Fatalf("expected *ClaudeProvider, got %T", p)
		}
		if cp.apiKey != "claude-secret" {
			t.Fatalf("expected claude api key from env, got %q", cp.apiKey)
		}
	})

	t.Run("codex binary fallback", func(t *testing.T) {
		cfg2 := defaultConfigForFactoryTests()
		pc := cfg2.Provider("codex-cli")
		pc.BinaryPath = ""
		cfg2.SetProvider("codex-cli", pc)
		p, err := NewProvider(cfg2, "codex-cli")
		if err != nil {
			t.Fatalf("NewProvider(codex-cli): %v", err)
		}
		cp, ok := p.(*CodexCLIProvider)
		if !ok {
			t.Fatalf("expected *CodexCLIProvider, got %T", p)
		}
		if cp.binary != "codex" {
			t.Fatalf("expected codex binary fallback, got %q", cp.binary)
		}
	})

	t.Run("default provider path", func(t *testing.T) {
		cfg3 := defaultConfigForFactoryTests()
		cfg3.DefaultProvider = "mock"
		p, err := NewProvider(cfg3, "")
		if err != nil {
			t.Fatalf("NewProvider(default): %v", err)
		}
		if p.Name() != "mock" {
			t.Fatalf("expected default mock provider, got %q", p.Name())
		}
	})

	t.Run("unsupported provider", func(t *testing.T) {
		_, err := NewProvider(cfg, "unsupported-provider")
		if err == nil || !strings.Contains(err.Error(), "unsupported provider") {
			t.Fatalf("expected unsupported provider error, got %v", err)
		}
	})

	t.Run("withFallback helper", func(t *testing.T) {
		if got := withFallback("a", "b", "c"); got != "a" {
			t.Fatalf("expected primary value, got %q", got)
		}
		if got := withFallback("", "", "c"); got != "c" {
			t.Fatalf("expected fallback value, got %q", got)
		}
		if got := withFallback(""); got != "" {
			t.Fatalf("expected empty fallback result, got %q", got)
		}
	})
}

func defaultConfigForFactoryTests() *cfgpkg.Config {
	cfg := cfgpkg.Default()
	openAI := cfg.Provider("openai")
	openAI.APIKeyEnv = "TEST_OPENAI_KEY"
	cfg.SetProvider("openai", openAI)

	claude := cfg.Provider("claude")
	claude.APIKeyEnv = "TEST_CLAUDE_KEY"
	cfg.SetProvider("claude", claude)
	return cfg
}
