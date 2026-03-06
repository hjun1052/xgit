package workflow

import (
	"context"
	"strings"
	"testing"

	"github.com/hjun1052/xgit/internal/model"
)

func TestIsRetryableProviderError(t *testing.T) {
	cases := []struct {
		errMsg string
		want   bool
	}{
		{"openai error (429): rate limit", true},
		{"request timed out", true},
		{"connection reset by peer", true},
		{"codex cli failed: signal: killed", true},
		{"json decode failed: unexpected end of JSON input", true},
		{"unsupported provider", false},
	}

	for _, tc := range cases {
		got := isRetryableProviderError(testErr(tc.errMsg))
		if got != tc.want {
			t.Fatalf("msg=%q want=%v got=%v", tc.errMsg, tc.want, got)
		}
	}
}

func TestIsPromptTooLargeError(t *testing.T) {
	cases := []struct {
		errMsg string
		want   bool
	}{
		{"maximum context length exceeded", true},
		{"too many tokens in request", true},
		{"http 413 payload too large", true},
		{"connection reset by peer", false},
	}
	for _, tc := range cases {
		got := isPromptTooLargeError(testErr(tc.errMsg))
		if got != tc.want {
			t.Fatalf("msg=%q want=%v got=%v", tc.errMsg, tc.want, got)
		}
	}
}

func TestShrinkRequestForRetry(t *testing.T) {
	req := struct {
		system string
		user   string
	}{
		system: "system",
		user:   strings.Repeat("x", 5000),
	}
	next, changed := shrinkRequestForRetry(model.Request{
		SystemPrompt: req.system,
		UserPrompt:   req.user,
	}, 2000)
	if !changed {
		t.Fatalf("expected changed=true")
	}
	if len(next.UserPrompt) >= len(req.user) {
		t.Fatalf("expected shorter prompt")
	}
	if next.SystemPrompt != req.system {
		t.Fatalf("expected system prompt unchanged")
	}
}

type captureProvider struct {
	req model.Request
}

func (p *captureProvider) Name() string { return "capture" }

func (p *captureProvider) Generate(_ context.Context, req model.Request) (model.Response, error) {
	p.req = req
	return model.Response{Text: "ok"}, nil
}

func TestGenerateWithRetryRedactsPrompts(t *testing.T) {
	provider := &captureProvider{}
	setPromptRedactionEnabled(true)
	t.Setenv("XGIT_PROMPT_REDACTION", "")

	_, err := generateWithRetry(context.Background(), provider, model.Request{
		SystemPrompt: "system",
		UserPrompt:   "OPENAI_API_KEY=sk-abcdefghijklmnopqrstuvwxyz123456",
	})
	if err != nil {
		t.Fatalf("generateWithRetry failed: %v", err)
	}
	if strings.Contains(provider.req.UserPrompt, "sk-abcdefghijklmnopqrstuvwxyz123456") {
		t.Fatalf("expected prompt to be redacted, got: %s", provider.req.UserPrompt)
	}
}

func TestGenerateWithRetryRedactionCanBeDisabled(t *testing.T) {
	provider := &captureProvider{}
	setPromptRedactionEnabled(false)
	t.Setenv("XGIT_PROMPT_REDACTION", "")

	_, err := generateWithRetry(context.Background(), provider, model.Request{
		SystemPrompt: "system",
		UserPrompt:   "OPENAI_API_KEY=sk-abcdefghijklmnopqrstuvwxyz123456",
	})
	if err != nil {
		t.Fatalf("generateWithRetry failed: %v", err)
	}
	if !strings.Contains(provider.req.UserPrompt, "sk-abcdefghijklmnopqrstuvwxyz123456") {
		t.Fatalf("expected raw prompt when redaction disabled, got: %s", provider.req.UserPrompt)
	}
}

type testErr string

func (e testErr) Error() string { return string(e) }
