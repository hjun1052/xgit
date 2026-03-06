package prompt

import (
	"strings"
	"testing"
)

func TestMergePromptIncludesRelatedContext(t *testing.T) {
	conflicts := map[string]string{
		"b.go": "conflict B",
		"a.go": "conflict A",
	}
	related := map[string]string{
		"z_test.go": "test context",
	}
	_, user := MergePrompt(conflicts, related, "c1\nc2", "ours", "prefer backward compatibility")

	if !strings.Contains(user, "RELATED: z_test.go") {
		t.Fatalf("expected related context in prompt")
	}
	if !strings.Contains(user, "\"Rationale:\"") || !strings.Contains(user, "\"diff --git\"") {
		t.Fatalf("expected rationale+diff output instructions in prompt")
	}
	if !strings.Contains(user, "favor current branch") {
		t.Fatalf("expected direction guidance in prompt")
	}
	if !strings.Contains(user, "prefer backward compatibility") {
		t.Fatalf("expected custom guidance in prompt")
	}
	if strings.Index(user, "FILE: a.go") > strings.Index(user, "FILE: b.go") {
		t.Fatalf("expected deterministic sorted conflict order")
	}
}
