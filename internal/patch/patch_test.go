package patch

import "testing"

func TestExtractUnifiedDiff_Raw(t *testing.T) {
	in := "diff --git a/a.txt b/a.txt\n@@ -1 +1 @@\n-a\n+b\n"
	got := ExtractUnifiedDiff(in)
	if got == "" {
		t.Fatalf("expected diff, got empty")
	}
}

func TestExtractUnifiedDiff_Fenced(t *testing.T) {
	in := "```diff\ndiff --git a/a.txt b/a.txt\n@@ -1 +1 @@\n-a\n+b\n```"
	got := ExtractUnifiedDiff(in)
	if got == "" {
		t.Fatalf("expected fenced diff extraction")
	}
}

func TestExtractUnifiedDiff_WithAnalysisPrefix(t *testing.T) {
	in := "Here is the analysis.\n\nAnd patch:\n\ndiff --git a/a.txt b/a.txt\n@@ -1 +1 @@\n-a\n+b\n"
	got := ExtractUnifiedDiff(in)
	if got == "" {
		t.Fatalf("expected diff extraction from mixed content")
	}
	if got[:10] != "diff --git" {
		t.Fatalf("expected diff to start at header, got %q", got[:10])
	}
}

func TestPrepareUnifiedDiff_HunkOnlyWithFallbackFile(t *testing.T) {
	in := "@@ -1 +1 @@\n-a\n+b\n"
	got := PrepareUnifiedDiff(in, []string{"pkg/a.txt"})
	if got == "" {
		t.Fatalf("expected prepared diff")
	}
	if got[:10] != "diff --git" {
		t.Fatalf("expected synthesized diff header, got %q", got[:10])
	}
}

func TestPrepareUnifiedDiff_AddDiffHeaderWhenMissing(t *testing.T) {
	in := "--- a/a.txt\n+++ b/a.txt\n@@ -1 +1 @@\n-a\n+b\n"
	got := PrepareUnifiedDiff(in, nil)
	if got == "" {
		t.Fatalf("expected prepared diff")
	}
	if got[:10] != "diff --git" {
		t.Fatalf("expected prefixed diff header, got %q", got[:10])
	}
}

func TestPrepareUnifiedDiff_NormalizesCRLF(t *testing.T) {
	in := "diff --git a/a.txt b/a.txt\r\n--- a/a.txt\r\n+++ b/a.txt\r\n@@ -1 +1 @@\r\n-a\r\n+b\r\n"
	got := PrepareUnifiedDiff(in, nil)
	if got == "" {
		t.Fatalf("expected prepared diff")
	}
	if containsCRLF(got) {
		t.Fatalf("expected CRLF to be normalized to LF")
	}
}

func TestPrepareUnifiedDiff_PreservesBlankContextLine(t *testing.T) {
	in := "```diff\ndiff --git a/README.md b/README.md\n--- a/README.md\n+++ b/README.md\n@@ -1,2 +1,2 @@\n-# Project\n+# Project (Refactored)\n \n```"
	got := PrepareUnifiedDiff(in, nil)
	if got == "" {
		t.Fatalf("expected prepared diff")
	}
	if !containsLine(got, " ") {
		t.Fatalf("expected blank context line with diff-space prefix, got:\n%s", got)
	}
}

func TestTargetFilesFromDiffHeader(t *testing.T) {
	in := "diff --git a/a.txt b/a.txt\n--- a/a.txt\n+++ b/a.txt\n@@ -1 +1 @@\n-a\n+b\n"
	got := TargetFiles(in)
	if len(got) != 1 || got[0] != "a.txt" {
		t.Fatalf("unexpected target files: %v", got)
	}
}

func TestTargetFilesRename(t *testing.T) {
	in := "diff --git a/auth.go b/divide.go\nsimilarity index 100%\nrename from auth.go\nrename to divide.go\n--- a/auth.go\n+++ b/divide.go\n"
	got := TargetFiles(in)
	if len(got) != 2 {
		t.Fatalf("expected both paths for rename, got: %v", got)
	}
}

func containsCRLF(s string) bool {
	for i := 0; i+1 < len(s); i++ {
		if s[i] == '\r' && s[i+1] == '\n' {
			return true
		}
	}
	return false
}

func containsLine(s, line string) bool {
	start := 0
	for start <= len(s) {
		next := start
		for next < len(s) && s[next] != '\n' {
			next++
		}
		if s[start:next] == line {
			return true
		}
		if next == len(s) {
			break
		}
		start = next + 1
	}
	return false
}
