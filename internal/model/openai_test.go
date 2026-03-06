package model

import "testing"

func TestParseOpenAIResponseText_OutputText(t *testing.T) {
	body := []byte(`{"output_text":"hello"}`)
	if got := parseOpenAIResponseText(body); got != "hello" {
		t.Fatalf("expected hello, got %q", got)
	}
}

func TestParseOpenAIResponseText_Nested(t *testing.T) {
	body := []byte(`{"output":[{"content":[{"text":"a"},{"text":"b"}]}]}`)
	if got := parseOpenAIResponseText(body); got != "a\nb" {
		t.Fatalf("unexpected parse result: %q", got)
	}
}

func TestParseOpenAIResponseText_LooseFallback(t *testing.T) {
	body := []byte(`{"output_text":"hello world"`)
	if got := parseOpenAIResponseText(body); got != "hello world" {
		t.Fatalf("expected loose fallback parse, got %q", got)
	}
}
