package prompt

import "fmt"

// CommitPrompt builds instructions for generating a commit message from a diff.
func CommitPrompt(diff string) (string, string) {
	system := "You are a senior engineer writing precise commit messages."
	user := fmt.Sprintf(`Read the git diff and write a high-quality commit message.
Output format:
1) First line: conventional style summary <= 72 chars
2) Blank line
3) Bullet list with key changes

Diff:
%s`, diff)
	return system, user
}

// CommitRewritePrompt builds instructions for rewriting a commit message.
func CommitRewritePrompt(diff, currentMessage, instruction string) (string, string) {
	system := "You are a senior engineer rewriting commit messages based on user direction."
	user := fmt.Sprintf(`Rewrite the commit message based on the user's instruction.
Keep output format:
1) First line: conventional style summary <= 72 chars
2) Blank line
3) Bullet list with key changes

Current commit message:
%s

User instruction:
%s

Diff:
%s`, currentMessage, instruction, diff)
	return system, user
}

// ReviewPrompt builds instructions for AI-based diff review.
func ReviewPrompt(diff, format string) (string, string) {
	system := "You are a strict code reviewer. Find correctness, reliability, performance, and security risks."
	user := fmt.Sprintf(`Review this diff and provide:
- Risk score (low/medium/high)
- Critical findings with file-level references
- Suggested fixes
- Regression test ideas
Output format: %s

Diff:
%s`, format, diff)
	return system, user
}

// EnhancePrompt builds instructions for incremental code-quality improvements.
func EnhancePrompt(diff, focus string) (string, string) {
	system := "You are a senior refactoring engineer. Propose high-impact, low-risk improvements."
	user := fmt.Sprintf(`Analyze this diff and suggest improvements focused on: %s.
Output:
1) Short improvement summary (bullet list)
2) Optional unified diff patch if a safe concrete improvement is obvious

If outputting a patch, include plain unified diff (or fenced diff block).

Diff:
%s`, focus, diff)
	return system, user
}

// SafeRefactorPrompt builds strict behavior-preserving refactor instructions.
func SafeRefactorPrompt(diff, focus string) (string, string) {
	system := "You perform conservative refactors. Prioritize behavior preservation and minimal edits."
	user := fmt.Sprintf(`Given this branch diff, propose one safe refactor patch.
Focus: %s

Requirements:
- Keep behavior unchanged
- Keep patch scope as small as possible
- Return unified diff only (no markdown fences, no explanation)

Diff:
%s`, focus, diff)
	return system, user
}
