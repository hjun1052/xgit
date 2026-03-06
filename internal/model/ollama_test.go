package model

import "testing"

func TestParseOllamaResponseText_Typed(t *testing.T) {
	body := []byte(`{"response":"ok"}`)
	if got := parseOllamaResponseText(body); got != "ok" {
		t.Fatalf("unexpected parse result: %q", got)
	}
}

func TestParseOllamaResponseText_LooseFallback(t *testing.T) {
	body := []byte(`{"response":"ok"`)
	if got := parseOllamaResponseText(body); got != "ok" {
		t.Fatalf("expected loose fallback parse, got %q", got)
	}
}
