package model

import "testing"

func TestParseCodexJSONL(t *testing.T) {
	in := "{\"type\":\"event\"}\n{\"output_last_message\":\"done\"}\n"
	if got := parseCodexJSONL(in); got != "done" {
		t.Fatalf("expected done, got %q", got)
	}
}
