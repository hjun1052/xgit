package model

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type MockProvider struct{}

func (p *MockProvider) Name() string { return "mock" }

func (p *MockProvider) Generate(_ context.Context, req Request) (Response, error) {
	switch req.Task {
	case "commit-message":
		return Response{Text: "chore: mock generated commit message\n\n- summarize current diff changes"}, nil
	case "review":
		return Response{Text: "Risk score: low\n- Mock provider: no critical findings."}, nil
	case "compare":
		if strings.Contains(strings.ToLower(req.UserPrompt), "output format: json") {
			return Response{Text: `{"summary":"mock comparison summary","risk":"low","next_steps":["git diff --stat","xgit review --base main"]}`}, nil
		}
		return Response{Text: "Summary:\n- Mock comparison found a small, reviewable change set.\n\nKey areas:\n- calc.go carries the primary behavior change.\n\nRisk:\n- low\n\nSuggested next checks:\n1) git diff --stat\n2) xgit review --base main"}, nil
	case "enhance":
		switch strings.ToLower(strings.TrimSpace(os.Getenv("XGIT_MOCK_ENHANCE_MODE"))) {
		case "with-patch":
			return Response{
				Text: "Improvement ideas:\n- Simplify arithmetic helper\n\n" +
					"```diff\n" +
					"diff --git a/calc.go b/calc.go\n" +
					"--- a/calc.go\n" +
					"+++ b/calc.go\n" +
					"@@ -1,5 +1,5 @@\n" +
					" package calc\n" +
					" \n" +
					" func Add(a, b int) int {\n" +
					"-\treturn a + b + 1\n" +
					"+\treturn a + b\n" +
					" }\n" +
					"```",
			}, nil
		case "bad-patch":
			return Response{
				Text: "Improvement ideas:\n- Try this patch\n\n" +
					"```diff\n" +
					"diff --git a/missing.go b/missing.go\n" +
					"--- a/missing.go\n" +
					"+++ b/missing.go\n" +
					"@@ -1 +1 @@\n" +
					"-old\n" +
					"+new\n" +
					"```",
			}, nil
		}
		return Response{Text: "Improvement ideas:\n- Extract repeated logic into helper\n- Add guard clauses for readability"}, nil
	case "merge-resolution":
		mode := strings.ToLower(strings.TrimSpace(os.Getenv("XGIT_MOCK_MERGE_MODE")))
		switch mode {
		case "ours", "theirs":
			path, content, ok := extractFirstConflictFile(req.UserPrompt)
			if !ok {
				return Response{Text: "Unable to parse conflict input in mock mode."}, nil
			}
			resolved, changed := resolveConflictMarkers(content, mode)
			if !changed {
				return Response{Text: "Unable to generate patch in mock mode."}, nil
			}
			return Response{
				Text: "Rationale:\n- Mock merge mode resolved conflict markers deterministically.\n- This output is intended for deterministic local/CI tests.\n\n" +
					buildFullFilePatch(path, content, resolved),
			}, nil
		case "out-of-scope":
			return Response{
				Text: "Rationale:\n- Mock merge mode intentionally produces an out-of-scope patch for guardrail tests.\n\n" +
					"diff --git a/mock_out_of_scope.txt b/mock_out_of_scope.txt\n" +
					"new file mode 100644\n" +
					"index 0000000..1111111\n" +
					"--- /dev/null\n" +
					"+++ b/mock_out_of_scope.txt\n" +
					"@@ -0,0 +1 @@\n" +
					"+mock out of scope\n",
			}, nil
		default:
			return Response{Text: "Unable to generate patch in mock mode."}, nil
		}
	case "safe-refactor":
		return Response{Text: "diff --git a/README.md b/README.md\n--- a/README.md\n+++ b/README.md\n@@ -1,2 +1,2 @@\n-# Project\n+# Project (Refactored)\n \n"}, nil
	case "hist-debug":
		if strings.EqualFold(strings.TrimSpace(os.Getenv("XGIT_MOCK_HIST_MODE")), "with-patch") {
			return Response{
				Text: "Root cause appears to be logic regression in arithmetic branch.\n\n" +
					"```diff\n" +
					"diff --git a/calc.go b/calc.go\n" +
					"--- a/calc.go\n" +
					"+++ b/calc.go\n" +
					"@@ -1,5 +1,5 @@\n" +
					" package calc\n" +
					" \n" +
					" func Add(a, b int) int {\n" +
					"-\treturn a + b + 1\n" +
					"+\treturn a + b\n" +
					" }\n" +
					"```",
			}, nil
		}
		return Response{Text: "Root cause appears to be logic regression in arithmetic branch."}, nil
	case "test-fix":
		return Response{Text: "diff --git a/calc.go b/calc.go\n--- a/calc.go\n+++ b/calc.go\n@@ -1,5 +1,5 @@\n package calc\n \n func Add(a, b int) int {\n-\treturn a + b + 1\n+\treturn a + b\n }\n"}, nil
	case "pr-split":
		switch strings.ToLower(strings.TrimSpace(os.Getenv("XGIT_MOCK_PRSPLIT_MODE"))) {
		case "invalid-json":
			return Response{Text: "not-json-plan"}, nil
		case "empty-name":
			return Response{Text: `{"summary":"mock split plan","splits":[{"name":"!!!","message":"","rationale":"mock","files":["README.md"]}]}`}, nil
		}
		return Response{Text: `{"summary":"mock split plan","splits":[{"name":"core","message":"chore: core split","rationale":"mock","files":["README.md"]}]}`}, nil
	case "explain-history":
		return Response{Text: "Timeline summary:\n- Initial baseline commit established core module.\n- Recent commits focus on demo workflows and regression scenarios.\n\nKey turning points:\n- 8fd737a: baseline functionality\n- 9041482: behavior change introduced regression risk\n\nRisk hotspots:\n- Core arithmetic helpers changed without broader assertions.\n\nSuggested next checks:\n- inspect calc.go and calc_test.go around behavioral commits."}, nil
	case "doc":
		return Response{Text: "# Mock README\n\nGenerated by mock provider."}, nil
	case "do-git":
		return Response{Text: "Goal interpretation:\n- You want the safest command sequence for the described Git task.\n\nRecommended command set:\n1) git status --short\n2) git diff main...HEAD --stat\n3) git diff main...HEAD\n4) xgit compare main HEAD\n\nWhy these commands:\n- status shows your current working tree\n- diff --stat shows scope before opening the full diff\n- diff gives the exact content changes\n- xgit compare adds a semantic summary\n\nSafety notes:\n- Replace main with your actual base branch if needed.\n- Review the diff before running any write operation."}, nil
	default:
		return Response{Text: fmt.Sprintf("mock response for task=%s", req.Task)}, nil
	}
}

func extractFirstConflictFile(prompt string) (path, content string, ok bool) {
	lines := strings.Split(strings.ReplaceAll(prompt, "\r\n", "\n"), "\n")
	for i := 0; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		if !strings.HasPrefix(line, "--- FILE: ") || !strings.HasSuffix(line, " ---") {
			continue
		}
		path = strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(line, "--- FILE: "), " ---"))
		start := i + 1
		end := len(lines)
		for j := start; j < len(lines); j++ {
			next := strings.TrimSpace(lines[j])
			if (strings.HasPrefix(next, "--- FILE: ") && strings.HasSuffix(next, " ---")) ||
				strings.HasPrefix(next, "Related files/context") ||
				strings.HasPrefix(next, "Output format:") {
				end = j
				break
			}
		}
		content = strings.Join(lines[start:end], "\n")
		content = strings.TrimSuffix(content, "\n")
		if strings.Contains(content, "<<<<<<<") && strings.Contains(content, "=======") && strings.Contains(content, ">>>>>>>") {
			return path, content, true
		}
	}
	return "", "", false
}

func resolveConflictMarkers(content, mode string) (string, bool) {
	lines := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")
	var out []string
	changed := false

	for i := 0; i < len(lines); {
		line := lines[i]
		if !strings.HasPrefix(line, "<<<<<<<") {
			out = append(out, line)
			i++
			continue
		}
		changed = true
		i++
		var ours []string
		for i < len(lines) && !strings.HasPrefix(lines[i], "=======") {
			ours = append(ours, lines[i])
			i++
		}
		if i >= len(lines) {
			return content, false
		}
		i++ // skip =======
		var theirs []string
		for i < len(lines) && !strings.HasPrefix(lines[i], ">>>>>>>") {
			theirs = append(theirs, lines[i])
			i++
		}
		if i >= len(lines) {
			return content, false
		}
		i++ // skip >>>>>>>

		if mode == "theirs" {
			out = append(out, theirs...)
		} else {
			out = append(out, ours...)
		}
	}

	resolved := strings.Join(out, "\n")
	if strings.HasSuffix(content, "\n") {
		resolved += "\n"
	}
	return resolved, changed
}

func buildFullFilePatch(path, original, resolved string) string {
	orig := normalizeTextForPatch(original)
	next := normalizeTextForPatch(resolved)
	origLines := splitPatchLines(orig)
	nextLines := splitPatchLines(next)

	var b strings.Builder
	b.WriteString("diff --git a/")
	b.WriteString(path)
	b.WriteString(" b/")
	b.WriteString(path)
	b.WriteString("\n--- a/")
	b.WriteString(path)
	b.WriteString("\n+++ b/")
	b.WriteString(path)
	b.WriteString("\n@@ -")
	b.WriteString(hunkRange(origLines))
	b.WriteString(" +")
	b.WriteString(hunkRange(nextLines))
	b.WriteString(" @@\n")
	for _, line := range origLines {
		b.WriteString("-")
		b.WriteString(line)
		b.WriteString("\n")
	}
	for _, line := range nextLines {
		b.WriteString("+")
		b.WriteString(line)
		b.WriteString("\n")
	}
	return b.String()
}

func normalizeTextForPatch(s string) string {
	return strings.ReplaceAll(s, "\r\n", "\n")
}

func splitPatchLines(s string) []string {
	if s == "" {
		return nil
	}
	s = strings.TrimSuffix(s, "\n")
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}

func hunkRange(lines []string) string {
	n := len(lines)
	switch n {
	case 0:
		return "0,0"
	case 1:
		return "1"
	default:
		return "1," + strconv.Itoa(n)
	}
}
