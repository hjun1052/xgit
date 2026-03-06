package patch

import (
	"fmt"
	"strings"
)

func PrepareUnifiedDiff(text string, fallbackFiles []string) string {
	patch := ExtractUnifiedDiff(text)
	if patch == "" {
		return ""
	}

	patch = strings.ReplaceAll(patch, "\r\n", "\n")
	patch = strings.Trim(patch, "\n")
	if patch == "" {
		return ""
	}
	patch += "\n"

	// If model returned hunk-only patch, synthesize headers when target file is known.
	if strings.HasPrefix(patch, "@@ ") && len(fallbackFiles) == 1 {
		target := normalizePath(fallbackFiles[0])
		if target != "" {
			return fmt.Sprintf("diff --git a/%s b/%s\n--- a/%s\n+++ b/%s\n%s", target, target, target, target, patch)
		}
	}

	// If model returned old/new headers without diff header, prepend one.
	if !strings.HasPrefix(patch, "diff --git ") && strings.HasPrefix(patch, "--- ") {
		lines := strings.Split(patch, "\n")
		if len(lines) >= 2 && strings.HasPrefix(lines[0], "--- ") && strings.HasPrefix(lines[1], "+++ ") {
			left := normalizePath(strings.TrimSpace(strings.TrimPrefix(lines[0], "--- ")))
			right := normalizePath(strings.TrimSpace(strings.TrimPrefix(lines[1], "+++ ")))
			if left != "" && right != "" {
				return fmt.Sprintf("diff --git a/%s b/%s\n%s", left, right, patch)
			}
		}
	}

	return patch
}

func ExtractUnifiedDiff(text string) string {
	raw := strings.ReplaceAll(text, "\r\n", "\n")
	if strings.TrimSpace(raw) == "" {
		return ""
	}
	if strings.Contains(raw, "\n*** Begin Patch") {
		return ""
	}

	fenced := extractFencedBlock(raw)
	if fenced != "" {
		raw = fenced
	}

	if idx := strings.Index(raw, "diff --git "); idx >= 0 {
		return strings.Trim(raw[idx:], "\n") + "\n"
	}
	if idx := strings.Index(raw, "\n--- "); idx >= 0 && strings.Contains(raw[idx+1:], "\n+++ ") {
		return strings.Trim(raw[idx+1:], "\n") + "\n"
	}
	if strings.HasPrefix(raw, "--- ") && strings.Contains(raw, "\n+++ ") {
		return strings.Trim(raw, "\n") + "\n"
	}

	if idx := strings.Index(raw, "\n@@ "); idx >= 0 {
		return strings.Trim(raw[idx+1:], "\n") + "\n"
	}
	raw = strings.TrimLeft(raw, "\n")
	if strings.HasPrefix(raw, "@@ ") {
		return strings.Trim(raw, "\n") + "\n"
	}
	return ""
}

// TargetFiles extracts likely target file paths from unified diff text.
func TargetFiles(patch string) []string {
	patch = strings.ReplaceAll(patch, "\r\n", "\n")
	lines := strings.Split(strings.TrimSpace(patch), "\n")
	seen := map[string]bool{}
	files := make([]string, 0)

	add := func(path string) {
		path = normalizePath(path)
		if path == "" || seen[path] {
			return
		}
		seen[path] = true
		files = append(files, path)
	}

	for _, line := range lines {
		if strings.HasPrefix(line, "diff --git ") {
			parts := strings.Fields(line)
			if len(parts) >= 4 {
				add(parts[2])
				add(parts[3])
			}
			continue
		}
		if strings.HasPrefix(line, "+++ ") {
			add(strings.TrimSpace(strings.TrimPrefix(line, "+++ ")))
		}
	}
	return files
}

func normalizePath(path string) string {
	path = strings.TrimSpace(path)
	path = strings.TrimPrefix(path, "a/")
	path = strings.TrimPrefix(path, "b/")
	path = strings.TrimPrefix(path, "./")
	path = strings.TrimSpace(path)
	if path == "" || path == "/dev/null" {
		return ""
	}
	return path
}

func extractFencedBlock(s string) string {
	start := strings.Index(s, "```")
	if start < 0 {
		return ""
	}
	rest := s[start+3:]
	newline := strings.Index(rest, "\n")
	if newline < 0 {
		return ""
	}
	rest = rest[newline+1:]
	end := strings.Index(rest, "```")
	if end < 0 {
		return ""
	}
	return strings.Trim(rest[:end], "\n")
}
