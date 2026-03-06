package model

import "testing"

func TestParseClaudeResponseText_Typed(t *testing.T) {
	body := []byte(`{"content":[{"type":"text","text":"alpha"},{"type":"text","text":"beta"}]}`)
	if got := parseClaudeResponseText(body); got != "alpha\nbeta" {
		t.Fatalf("unexpected parse result: %q", got)
	}
}

func TestParseClaudeResponseText_LooseFallback(t *testing.T) {
	body := []byte(`{"content":[{"type":"text","text":"alpha"},{"type":"text","text":"beta"}]`)
	if got := parseClaudeResponseText(body); got != "alpha\nbeta" {
		t.Fatalf("expected loose fallback parse, got %q", got)
	}
}
