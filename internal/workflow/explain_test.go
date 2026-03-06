package workflow

import "testing"

func TestTruncate(t *testing.T) {
	in := "1234567890"
	if got := truncate(in, 10); got != in {
		t.Fatalf("unexpected unchanged truncate: %q", got)
	}
	if got := truncate(in, 5); got != "12345" {
		t.Fatalf("expected hard truncate for tiny max, got %q", got)
	}
	if got := truncate("abcdefghijklmnopqrstuvwxyz", 12); got[:12] != "abcdefghijkl" {
		t.Fatalf("unexpected prefix: %q", got)
	}
}
