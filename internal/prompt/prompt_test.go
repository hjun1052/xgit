package prompt

import (
	"strings"
	"testing"
)

func TestEnhancePrompt(t *testing.T) {
	system, user := EnhancePrompt("diff --git a/a b/a", "readability")
	if !strings.Contains(system, "refactoring") {
		t.Fatalf("unexpected system prompt: %s", system)
	}
	if !strings.Contains(user, "readability") {
		t.Fatalf("expected focus in user prompt")
	}
	if !strings.Contains(user, "diff --git") {
		t.Fatalf("expected diff in user prompt")
	}
}

func TestCommitRewritePrompt(t *testing.T) {
	system, user := CommitRewritePrompt("diff --git a/a b/a", "feat: old", "make it shorter")
	if !strings.Contains(system, "rewriting commit messages") {
		t.Fatalf("unexpected system prompt: %s", system)
	}
	if !strings.Contains(user, "make it shorter") {
		t.Fatalf("expected instruction in user prompt")
	}
	if !strings.Contains(user, "feat: old") {
		t.Fatalf("expected current commit message in user prompt")
	}
}

func TestExplainHistoryPrompt(t *testing.T) {
	system, user := ExplainHistoryPrompt("main..HEAD", "abc123 user change")
	if !strings.Contains(system, "git history") {
		t.Fatalf("unexpected system prompt: %s", system)
	}
	if !strings.Contains(user, "main..HEAD") {
		t.Fatalf("expected range in prompt")
	}
	if !strings.Contains(user, "abc123 user change") {
		t.Fatalf("expected history body in prompt")
	}
}

func TestSafeRefactorPrompt(t *testing.T) {
	system, user := SafeRefactorPrompt("diff --git a/a b/a", "structure")
	if !strings.Contains(system, "conservative refactors") {
		t.Fatalf("unexpected system prompt: %s", system)
	}
	if !strings.Contains(user, "Focus: structure") {
		t.Fatalf("expected focus in prompt")
	}
	if !strings.Contains(user, "unified diff only") {
		t.Fatalf("expected output constraints in prompt")
	}
}

func TestPRSplitPrompt(t *testing.T) {
	system, user := PRSplitPrompt("main", []string{"a.go", "b.go"}, "diff --git a/a.go b/a.go")
	if !strings.Contains(system, "logical, independently reviewable") {
		t.Fatalf("unexpected system prompt: %s", system)
	}
	if !strings.Contains(user, `"splits"`) {
		t.Fatalf("expected json schema in prompt")
	}
	if !strings.Contains(user, "a.go") || !strings.Contains(user, "b.go") {
		t.Fatalf("expected changed files list in prompt")
	}
}
