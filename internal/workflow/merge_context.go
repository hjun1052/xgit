package workflow

import (
	"path/filepath"
	"sort"
	"strings"

	"github.com/hjun1052/xgit/internal/gitutil"
)

func buildMergeRelatedContext(conflictFiles []string, limit int) map[string]string {
	if limit <= 0 {
		limit = 8
	}
	tracked, err := gitutil.TrackedFiles()
	if err != nil || len(tracked) == 0 {
		return map[string]string{}
	}
	selected := selectRelatedFiles(conflictFiles, tracked, limit)
	if len(selected) == 0 {
		return map[string]string{}
	}
	out := map[string]string{}
	totalChars := 0
	const maxTotalChars = 12000
	const maxFileChars = 2000
	for _, file := range selected {
		if gitutil.IsLikelyBinaryFile(file) {
			continue
		}
		content, err := gitutil.ReadFile(file)
		if err != nil {
			continue
		}
		if len(content) > maxFileChars {
			content = content[:maxFileChars] + "\n...[truncated]"
		}
		if totalChars+len(content) > maxTotalChars {
			remaining := maxTotalChars - totalChars
			if remaining <= 0 {
				break
			}
			if remaining > len("\n...[truncated]") {
				content = content[:remaining-len("\n...[truncated]")] + "\n...[truncated]"
			} else {
				content = content[:remaining]
			}
		}
		out[file] = content
		totalChars += len(content)
		if totalChars >= maxTotalChars {
			break
		}
	}
	return out
}

func selectRelatedFiles(conflictFiles, tracked []string, limit int) []string {
	if limit <= 0 {
		limit = 8
	}
	conflictSet := map[string]struct{}{}
	for _, f := range conflictFiles {
		conflictSet[f] = struct{}{}
	}

	type candidate struct {
		path  string
		score int
	}
	candByPath := map[string]int{}

	for _, conflict := range conflictFiles {
		cDir := filepath.Dir(conflict)
		cBase := strings.TrimSuffix(filepath.Base(conflict), filepath.Ext(conflict))
		cExt := filepath.Ext(conflict)
		for _, file := range tracked {
			if _, isConflict := conflictSet[file]; isConflict {
				continue
			}
			score := 0
			fDir := filepath.Dir(file)
			fBase := strings.TrimSuffix(filepath.Base(file), filepath.Ext(file))
			if fDir == cDir {
				score += 3
			}
			if filepath.Ext(file) == cExt {
				score += 1
			}
			if strings.Contains(fBase, cBase) || strings.Contains(cBase, fBase) {
				score += 3
			}
			if strings.HasSuffix(file, "_test.go") && (fDir == cDir || strings.Contains(fBase, cBase)) {
				score += 4
			}
			if strings.Contains(file, "/test/") || strings.Contains(file, "tests/") {
				score += 1
			}
			if score > candByPath[file] {
				candByPath[file] = score
			}
		}
	}

	candidates := make([]candidate, 0, len(candByPath))
	for path, score := range candByPath {
		if score <= 0 {
			continue
		}
		candidates = append(candidates, candidate{path: path, score: score})
	}
	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].score == candidates[j].score {
			return candidates[i].path < candidates[j].path
		}
		return candidates[i].score > candidates[j].score
	})

	if len(candidates) > limit {
		candidates = candidates[:limit]
	}
	selected := make([]string, 0, len(candidates))
	for _, c := range candidates {
		selected = append(selected, c.path)
	}
	return selected
}
