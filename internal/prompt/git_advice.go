package prompt

import "fmt"

// ComparePrompt builds instructions for comparing two revisions or ranges.
func ComparePrompt(scope, diff, format string) (string, string) {
	system := "You compare git revisions for engineers. Be concrete, concise, and operationally useful."
	user := fmt.Sprintf(`Compare this git change set and provide:
- High-level summary
- Most important changed areas with file references
- Behavioral, rollout, or merge risks
- Suggested next git/xgit commands to inspect further
Output format: %s

Scope: %s

Diff:
%s`, format, scope, diff)
	return system, user
}

// DoGitPrompt builds instructions for recommending git command sets from natural language.
func DoGitPrompt(goal, repoContext string) (string, string) {
	system := "You translate natural-language Git goals into safe, practical command sequences."
	user := fmt.Sprintf(`A user does not know which git commands to run.
Recommend a concise command set that accomplishes the goal safely.

Output:
1) Goal interpretation
2) Recommended command set (ordered, copy-pastable)
3) Short explanation for each command
4) Safety notes before any destructive command

Rules:
- Prefer read-only inspection commands first
- Prefer native git commands, but include xgit commands when they materially help
- Use the preferred comparison base from repository context when one is provided
- Do not assume remote refs such as origin/main exist unless repository context supports that
- If the request is ambiguous, state the assumption briefly and continue

Goal:
%s

%s`, goal, repoContext)
	return system, user
}
