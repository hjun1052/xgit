package prompt

import (
	"fmt"
	"strings"
)

// TestFixPrompt builds instructions for test-fix patch generation.
func TestFixPrompt(testCmd, failureLog, recentCommits string) (string, string) {
	system := "You fix failing tests by proposing minimal safe unified diffs."
	user := fmt.Sprintf(`Tests are failing. Propose a minimal patch to fix them.
Return unified diff only.

Test command: %s

Failure log:
%s

Recent commits:
%s`, testCmd, failureLog, recentCommits)
	return system, user
}

// DocPrompt builds instructions for README generation.
func DocPrompt(files []string, recentCommits string) (string, string) {
	system := "You write concise, practical engineering documentation."
	user := fmt.Sprintf(`Generate a README.md for this repository.
Include:
- project purpose
- setup
- common commands
- architecture overview
- limitations

Tracked files (sample):
%s

Recent commits:
%s`, strings.Join(files, "\n"), recentCommits)
	return system, user
}

// PRSplitPrompt builds instructions for splitting a large diff into logical chunks.
func PRSplitPrompt(base string, changedFiles []string, diff string) (string, string) {
	system := "You split code changes into logical, independently reviewable PR chunks."
	user := fmt.Sprintf(`Split the following branch diff into logical PR chunks.
Base: %s

Return STRICT JSON only with this schema:
{
  "summary": "short summary",
  "splits": [
    {
      "name": "short-kebab-name",
      "message": "conventional commit style message",
      "rationale": "why this chunk exists",
      "files": ["path1", "path2"]
    }
  ]
}

Constraints:
- File-level split only (do not split single files into multiple chunks)
- Every file should appear in at most one split
- Prefer 2-5 splits total
- Use only files from the provided changed file list

Changed files:
%s

Diff:
%s`, base, strings.Join(changedFiles, "\n"), diff)
	return system, user
}

// PatchRepairPrompt builds instructions for patch normalization/repair.
func PatchRepairPrompt(rawOutput, patchErr string, fallbackFiles []string) (string, string) {
	system := "You normalize malformed git patches. Return only valid unified diff text."
	user := fmt.Sprintf(`The model output below should contain a patch but failed git apply --check.
Repair and return only a valid unified diff patch (no markdown fences, no explanation).
If multiple files are present, preserve exact paths.

Patch check error:
%s

Expected target files (if known):
%s

Raw model output:
%s`, patchErr, strings.Join(fallbackFiles, ", "), rawOutput)
	return system, user
}
