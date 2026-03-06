package workflow

import (
	"strings"

	"github.com/hjun1052/xgit/internal/patch"
)

func extractMergeRationale(raw string) string {
	text := strings.TrimSpace(raw)
	if text == "" {
		return ""
	}

	diff := strings.TrimSpace(patch.ExtractUnifiedDiff(text))
	if diff == "" {
		return text
	}

	if idx := strings.Index(text, diff); idx >= 0 {
		rationale := strings.TrimSpace(text[:idx])
		rationale = strings.TrimSpace(strings.TrimSuffix(rationale, "```"))
		rationale = strings.TrimSpace(strings.TrimSuffix(rationale, "```diff"))
		return rationale
	}

	if fence := strings.Index(text, "```"); fence >= 0 {
		return strings.TrimSpace(text[:fence])
	}
	return ""
}
