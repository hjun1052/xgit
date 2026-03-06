package prompt

import "strings"

// MergePrompt builds conflict-resolution instructions with optional direction
// and user guidance, plus relevant context snippets.
func MergePrompt(conflicts map[string]string, related map[string]string, recentCommits, direction, guidance string) (string, string) {
	system := "You resolve git conflicts safely. Return a short rationale and a valid unified diff patch."
	user := "Resolve the following conflicts semantically. Keep behavior compatible.\n\nRecent commits:\n" + recentCommits + "\n\n"
	direction = strings.ToLower(strings.TrimSpace(direction))
	switch direction {
	case "ours":
		user += "Direction preference: favor current branch (ours/HEAD) when ambiguous.\n\n"
	case "theirs":
		user += "Direction preference: favor incoming branch (theirs) when ambiguous.\n\n"
	default:
		user += "Direction preference: balanced (choose safest behavior-preserving merge).\n\n"
	}
	if strings.TrimSpace(guidance) != "" {
		user += "Additional user guidance:\n" + strings.TrimSpace(guidance) + "\n\n"
	}
	conflictPaths := sortedKeys(conflicts)
	for _, path := range conflictPaths {
		content := conflicts[path]
		user += "--- FILE: " + path + " ---\n" + content + "\n\n"
	}
	if len(related) > 0 {
		user += "Related files/context (use as references only):\n\n"
		relatedPaths := sortedKeys(related)
		for _, path := range relatedPaths {
			user += "--- RELATED: " + path + " ---\n" + related[path] + "\n\n"
		}
	}
	user += `Output format:
1) "Rationale:" with 2-5 concise bullets
2) Unified diff patch starting with "diff --git"

Do not use markdown fences.`
	return system, user
}
