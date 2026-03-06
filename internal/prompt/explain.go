package prompt

import (
	"fmt"
	"strings"
)

// HistDebugPrompt builds analysis instructions for bisect-based regressions.
func HistDebugPrompt(firstBad, bisectLog, commitPatch string) (string, string) {
	system := "You are an expert at regression root-cause analysis."
	user := fmt.Sprintf(`Analyze regression data and provide:
1) Root cause summary
2) Why this commit introduced the bug
3) Minimal fix strategy
4) Optional unified diff patch if confident (as plain unified diff or fenced diff block)

First bad commit: %s

Bisect log:
%s

Commit patch:
%s`, firstBad, bisectLog, commitPatch)
	return system, user
}

// ExplainCommitPrompt builds instructions for commit-level explanation.
func ExplainCommitPrompt(commitHash, commitPatch string) (string, string) {
	system := "You explain commits clearly for engineers. Be concrete and avoid fluff."
	user := fmt.Sprintf(`Explain this commit in practical terms:
- What changed
- Why it likely changed
- Risk level (low/medium/high)
- What to verify after cherry-picking

Commit: %s
Patch:
%s`, commitHash, commitPatch)
	return system, user
}

// ExplainHistoryPrompt builds instructions for timeline-style history explanation.
func ExplainHistoryPrompt(revRange, history string) (string, string) {
	system := "You explain git history with concise, evidence-based summaries for engineers."
	scope := strings.TrimSpace(revRange)
	if scope == "" {
		scope = "(current branch recent history)"
	}
	user := fmt.Sprintf(`Explain this git history.
Scope: %s

Output:
1) Timeline summary (3-6 bullets)
2) Key turning points with commit hashes
3) Current risk/hotspot areas inferred from history
4) Suggested next files/commits to inspect

Commit history:
%s`, scope, history)
	return system, user
}

// ExplainFilePrompt builds instructions for file-role explanation.
func ExplainFilePrompt(path, content, history string) (string, string) {
	system := "You explain a source file's role in architecture."
	user := fmt.Sprintf(`Explain file responsibilities and how it fits in the repo.
Include:
- Primary responsibility
- Key functions/classes
- Upstream/downstream dependencies to inspect next
- Potential refactor opportunities

File: %s
Recent history:
%s

File content:
%s`, path, history, content)
	return system, user
}

// WhySymbolPrompt builds instructions for intent reconstruction by symbol.
func WhySymbolPrompt(symbol, pickaxeLog, grepHits string) (string, string) {
	system := "You infer historical intent of symbols using git history evidence."
	user := fmt.Sprintf(`Explain why this symbol exists.
Use evidence from history and code references.
Output:
- likely original purpose
- current role
- if obsolete, why
- safe removal checklist

Symbol: %s

Pickaxe history (-S):
%s

Current references:
%s`, symbol, pickaxeLog, grepHits)
	return system, user
}
