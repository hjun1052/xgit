package prompt

import (
	"strings"
	"testing"
)

func TestCommitAndReviewPrompts(t *testing.T) {
	system, user := CommitPrompt("diff --git a/a.go b/a.go")
	if !strings.Contains(system, "commit messages") {
		t.Fatalf("unexpected commit system prompt: %s", system)
	}
	if !strings.Contains(user, "Diff:") {
		t.Fatalf("expected commit user prompt to include diff label")
	}

	system, user = ReviewPrompt("diff --git a/a.go b/a.go", "md")
	if !strings.Contains(system, "strict code reviewer") {
		t.Fatalf("unexpected review system prompt: %s", system)
	}
	if !strings.Contains(user, "Risk score") || !strings.Contains(user, "Output format: md") {
		t.Fatalf("unexpected review user prompt: %s", user)
	}

	system, user = ComparePrompt("main vs HEAD", "diff --git a/a.go b/a.go", "json")
	if !strings.Contains(system, "compare git revisions") {
		t.Fatalf("unexpected compare system prompt: %s", system)
	}
	if !strings.Contains(user, "Scope: main vs HEAD") || !strings.Contains(user, "Output format: json") {
		t.Fatalf("unexpected compare user prompt: %s", user)
	}
}

func TestExplainFamilyPrompts(t *testing.T) {
	system, user := HistDebugPrompt("abc1234", "bisect log", "patch")
	if !strings.Contains(system, "regression root-cause") {
		t.Fatalf("unexpected hist-debug system prompt: %s", system)
	}
	if !strings.Contains(user, "First bad commit: abc1234") {
		t.Fatalf("expected first bad commit in hist-debug prompt")
	}

	system, user = ExplainCommitPrompt("abc1234", "patch")
	if !strings.Contains(system, "explain commits") {
		t.Fatalf("unexpected explain-commit system prompt: %s", system)
	}
	if !strings.Contains(user, "Commit: abc1234") {
		t.Fatalf("expected commit hash in explain-commit prompt")
	}

	system, user = ExplainFilePrompt("a.go", "content", "history")
	if !strings.Contains(system, "file's role") {
		t.Fatalf("unexpected explain-file system prompt: %s", system)
	}
	if !strings.Contains(user, "File: a.go") {
		t.Fatalf("expected file path in explain-file prompt")
	}

	system, user = WhySymbolPrompt("Add", "pickaxe", "hits")
	if !strings.Contains(system, "historical intent") {
		t.Fatalf("unexpected why-symbol system prompt: %s", system)
	}
	if !strings.Contains(user, "Symbol: Add") {
		t.Fatalf("expected symbol in why prompt")
	}
}

func TestAutomationPrompts(t *testing.T) {
	system, user := TestFixPrompt("go test ./...", "FAIL", "recent")
	if !strings.Contains(system, "failing tests") {
		t.Fatalf("unexpected test-fix system prompt: %s", system)
	}
	if !strings.Contains(user, "Test command: go test ./...") {
		t.Fatalf("expected test command in test-fix prompt")
	}

	system, user = DocPrompt([]string{"a.go", "b.go"}, "c1")
	if !strings.Contains(system, "engineering documentation") {
		t.Fatalf("unexpected doc system prompt: %s", system)
	}
	if !strings.Contains(user, "a.go\nb.go") {
		t.Fatalf("expected file list in doc prompt")
	}

	system, user = PatchRepairPrompt("raw", "patch err", []string{"a.go", "b.go"})
	if !strings.Contains(system, "normalize malformed git patches") {
		t.Fatalf("unexpected patch-repair system prompt: %s", system)
	}
	if !strings.Contains(user, "a.go, b.go") {
		t.Fatalf("expected fallback files in patch-repair prompt")
	}

	system, user = DoGitPrompt("compare my branch with main", "Repository context:\n- clean")
	if !strings.Contains(system, "natural-language Git goals") {
		t.Fatalf("unexpected do-git system prompt: %s", system)
	}
	if !strings.Contains(user, "Goal:\ncompare my branch with main") {
		t.Fatalf("expected goal in do-git prompt")
	}
	if !strings.Contains(user, "preferred comparison base") || !strings.Contains(user, "Do not assume remote refs") {
		t.Fatalf("expected remote-aware do-git rules, got %s", user)
	}
}
