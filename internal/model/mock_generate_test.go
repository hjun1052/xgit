package model

import (
	"context"
	"strings"
	"testing"
)

func TestMockProviderGenerateTaskVariants(t *testing.T) {
	p := &MockProvider{}

	tests := []struct {
		task    string
		wantSub string
	}{
		{task: "commit-message", wantSub: "chore: mock generated commit message"},
		{task: "review", wantSub: "Risk score: low"},
		{task: "compare", wantSub: "Mock comparison"},
		{task: "enhance", wantSub: "Improvement ideas:"},
		{task: "safe-refactor", wantSub: "diff --git a/README.md"},
		{task: "hist-debug", wantSub: "Root cause appears"},
		{task: "test-fix", wantSub: "diff --git a/calc.go"},
		{task: "pr-split", wantSub: `"summary":"mock split plan"`},
		{task: "explain-history", wantSub: "Timeline summary:"},
		{task: "doc", wantSub: "# Mock README"},
		{task: "do-git", wantSub: "Recommended command set:"},
		{task: "unknown-task", wantSub: "mock response for task=unknown-task"},
	}
	for _, tc := range tests {
		resp, err := p.Generate(context.Background(), Request{Task: tc.task})
		if err != nil {
			t.Fatalf("Generate(%s) returned error: %v", tc.task, err)
		}
		if !strings.Contains(resp.Text, tc.wantSub) {
			t.Fatalf("Generate(%s) = %q, want substring %q", tc.task, resp.Text, tc.wantSub)
		}
	}
}

func TestMockProviderGenerateMergeModes(t *testing.T) {
	p := &MockProvider{}
	conflictPrompt := `Resolve.

--- FILE: conflict.txt ---
<<<<<<< HEAD
left
=======
right
>>>>>>> topic

Output format:
`

	t.Setenv("XGIT_MOCK_MERGE_MODE", "ours")
	ours, err := p.Generate(context.Background(), Request{Task: "merge-resolution", UserPrompt: conflictPrompt})
	if err != nil {
		t.Fatalf("ours mode error: %v", err)
	}
	if !strings.Contains(ours.Text, "Rationale:") || !strings.Contains(ours.Text, "diff --git a/conflict.txt") {
		t.Fatalf("unexpected ours response: %q", ours.Text)
	}

	t.Setenv("XGIT_MOCK_MERGE_MODE", "theirs")
	theirs, err := p.Generate(context.Background(), Request{Task: "merge-resolution", UserPrompt: conflictPrompt})
	if err != nil {
		t.Fatalf("theirs mode error: %v", err)
	}
	if !strings.Contains(theirs.Text, "diff --git a/conflict.txt") {
		t.Fatalf("unexpected theirs response: %q", theirs.Text)
	}

	t.Setenv("XGIT_MOCK_MERGE_MODE", "out-of-scope")
	outOfScope, err := p.Generate(context.Background(), Request{Task: "merge-resolution", UserPrompt: conflictPrompt})
	if err != nil {
		t.Fatalf("out-of-scope mode error: %v", err)
	}
	if !strings.Contains(outOfScope.Text, "mock_out_of_scope.txt") {
		t.Fatalf("expected out-of-scope file marker, got %q", outOfScope.Text)
	}

	t.Setenv("XGIT_MOCK_MERGE_MODE", "ours")
	badPrompt, err := p.Generate(context.Background(), Request{Task: "merge-resolution", UserPrompt: "no conflict markers"})
	if err != nil {
		t.Fatalf("bad prompt mode error: %v", err)
	}
	if !strings.Contains(badPrompt.Text, "Unable to parse conflict input") {
		t.Fatalf("expected parse failure message, got %q", badPrompt.Text)
	}

	t.Setenv("XGIT_MOCK_MERGE_MODE", "")
	defaultMode, err := p.Generate(context.Background(), Request{Task: "merge-resolution", UserPrompt: conflictPrompt})
	if err != nil {
		t.Fatalf("default mode error: %v", err)
	}
	if !strings.Contains(defaultMode.Text, "Unable to generate patch in mock mode.") {
		t.Fatalf("expected default merge fallback message, got %q", defaultMode.Text)
	}
}

func TestMockProviderGeneratePRSplitModes(t *testing.T) {
	p := &MockProvider{}

	t.Setenv("XGIT_MOCK_PRSPLIT_MODE", "invalid-json")
	resp, err := p.Generate(context.Background(), Request{Task: "pr-split"})
	if err != nil {
		t.Fatalf("invalid-json mode error: %v", err)
	}
	if strings.TrimSpace(resp.Text) != "not-json-plan" {
		t.Fatalf("unexpected invalid-json response: %q", resp.Text)
	}

	t.Setenv("XGIT_MOCK_PRSPLIT_MODE", "empty-name")
	resp, err = p.Generate(context.Background(), Request{Task: "pr-split"})
	if err != nil {
		t.Fatalf("empty-name mode error: %v", err)
	}
	if !strings.Contains(resp.Text, `"name":"!!!"`) {
		t.Fatalf("unexpected empty-name response: %q", resp.Text)
	}

	t.Setenv("XGIT_MOCK_PRSPLIT_MODE", "")
	resp, err = p.Generate(context.Background(), Request{Task: "pr-split"})
	if err != nil {
		t.Fatalf("default mode error: %v", err)
	}
	if !strings.Contains(resp.Text, `"name":"core"`) {
		t.Fatalf("unexpected default pr-split response: %q", resp.Text)
	}
}
