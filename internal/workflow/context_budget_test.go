package workflow

import "testing"

func TestTruncateForPrompt(t *testing.T) {
	in := "abcdefghijklmnopqrstuvwxyz"
	out, truncated := truncateForPrompt(in, 10)
	if !truncated {
		t.Fatalf("expected truncated=true")
	}
	if len(out) > 10 {
		t.Fatalf("expected output length <= 10, got %d", len(out))
	}
}

func TestTruncateForPromptNoop(t *testing.T) {
	in := "short"
	out, truncated := truncateForPrompt(in, 10)
	if truncated {
		t.Fatalf("expected truncated=false")
	}
	if out != in {
		t.Fatalf("expected unchanged string")
	}
}
