package gitutil

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestFeatureStashLifecycle(t *testing.T) {
	withTempRepo(t, func(dir string) {
		writeFile(t, filepath.Join(dir, "a.txt"), "base\n")
		runCmd(t, dir, "git", "add", "a.txt")
		runCmd(t, dir, "git", "commit", "-m", "init")

		writeFile(t, filepath.Join(dir, "a.txt"), "base\nfeature\n")
		if err := StashFeature("auth", []string{"a.txt"}); err != nil {
			t.Fatalf("stash feature failed: %v", err)
		}

		stashes, err := ListFeatureStashes()
		if err != nil {
			t.Fatalf("list stashes failed: %v", err)
		}
		if len(stashes) == 0 {
			t.Fatalf("expected feature stash")
		}
		if !strings.Contains(stashes[0], "xgit-feature:auth") {
			t.Fatalf("unexpected stash entry: %s", stashes[0])
		}

		ref, err := FindFeatureStashRef("auth")
		if err != nil {
			t.Fatalf("find stash failed: %v", err)
		}
		if !strings.HasPrefix(ref, "stash@{") {
			t.Fatalf("unexpected stash ref: %s", ref)
		}

		if err := ApplyStash(ref, true); err != nil {
			t.Fatalf("pop stash failed: %v", err)
		}

		diff, err := StagedDiff()
		if err != nil {
			t.Fatalf("staged diff failed: %v", err)
		}
		if strings.TrimSpace(diff) != "" {
			t.Fatalf("expected unstaged restore; got staged diff: %s", diff)
		}
	})
}
