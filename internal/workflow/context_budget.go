package workflow

import (
	"fmt"
	"os"
)

const (
	maxCommitDiffChars   = 120000
	maxReviewDiffChars   = 120000
	maxEnhanceDiffChars  = 120000
	maxFailureLogChars   = 80000
	maxRecentCommitChars = 8000
)

func truncateForPrompt(s string, max int) (string, bool) {
	if max <= 0 || len(s) <= max {
		return s, false
	}
	suffix := "\n...[truncated]"
	if max <= len(suffix) {
		return s[:max], true
	}
	return s[:max-len(suffix)] + suffix, true
}

func warnPromptTruncation(label string, original, max int) {
	if label == "" {
		label = "context"
	}
	if original > 0 {
		fmt.Fprintf(os.Stderr, "[warning] %s was truncated for prompt budget (%d -> <=%d chars)\n", label, original, max)
		return
	}
	fmt.Fprintf(os.Stderr, "[warning] %s was truncated for prompt budget (max %d chars)\n", label, max)
}
