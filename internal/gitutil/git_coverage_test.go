package gitutil

import (
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestDiffAndTrackingHelpers(t *testing.T) {
	withTempRepo(t, func(dir string) {
		writeFile(t, filepath.Join(dir, "a.txt"), "v1\n")
		runCmd(t, dir, "git", "add", "a.txt")
		runCmd(t, dir, "git", "commit", "-m", "init")

		if err := EnsureRepository(); err != nil {
			t.Fatalf("EnsureRepository failed: %v", err)
		}
		content, err := ReadFile("a.txt")
		if err != nil {
			t.Fatalf("ReadFile failed: %v", err)
		}
		if !strings.Contains(content, "v1") {
			t.Fatalf("unexpected ReadFile content: %q", content)
		}
		files, err := ReadFiles([]string{"a.txt"})
		if err != nil {
			t.Fatalf("ReadFiles failed: %v", err)
		}
		if got := files["a.txt"]; !strings.Contains(got, "v1") {
			t.Fatalf("unexpected ReadFiles content: %q", got)
		}

		writeFile(t, filepath.Join(dir, "a.txt"), "v1\nwork\n")
		diff, err := WorkingDiff()
		if err != nil {
			t.Fatalf("WorkingDiff failed: %v", err)
		}
		if !strings.Contains(diff, "+work") {
			t.Fatalf("expected working diff to include +work, got: %s", diff)
		}

		if _, err := RangeDiff(""); err == nil {
			t.Fatalf("expected RangeDiff empty range error")
		}

		runCmd(t, dir, "git", "add", "a.txt")
		runCmd(t, dir, "git", "commit", "-m", "work")

		rangeDiff, err := RangeDiff("HEAD~1..HEAD")
		if err != nil {
			t.Fatalf("RangeDiff failed: %v", err)
		}
		if strings.TrimSpace(rangeDiff) == "" {
			t.Fatalf("expected non-empty range diff")
		}
		compareRange, err := CompareDiff("HEAD~1..HEAD", "", nil)
		if err != nil {
			t.Fatalf("CompareDiff(range) failed: %v", err)
		}
		if strings.TrimSpace(compareRange) == "" {
			t.Fatalf("expected non-empty compare diff for range")
		}

		baseBranch, err := CurrentBranch()
		if err != nil {
			t.Fatalf("CurrentBranch failed: %v", err)
		}
		remotes, err := ListRemotes()
		if err != nil {
			t.Fatalf("ListRemotes failed: %v", err)
		}
		if len(remotes) != 0 {
			t.Fatalf("expected no remotes in temp repo, got %v", remotes)
		}
		exists, err := RevisionExists(baseBranch)
		if err != nil {
			t.Fatalf("RevisionExists(%s) failed: %v", baseBranch, err)
		}
		if !exists {
			t.Fatalf("expected current branch revision %q to exist", baseBranch)
		}
		exists, err = RevisionExists("origin/main")
		if err != nil {
			t.Fatalf("RevisionExists(origin/main) failed: %v", err)
		}
		if exists {
			t.Fatalf("did not expect origin/main to exist before a remote is configured")
		}
		runCmd(t, dir, "git", "remote", "add", "origin", "https://example.com/demo.git")
		remotes, err = ListRemotes()
		if err != nil {
			t.Fatalf("ListRemotes after add failed: %v", err)
		}
		if len(remotes) != 1 || remotes[0] != "origin" {
			t.Fatalf("expected origin remote, got %v", remotes)
		}
		if err := CheckoutBranch("feature", "", false); err != nil {
			t.Fatalf("CheckoutBranch failed: %v", err)
		}
		writeFile(t, filepath.Join(dir, "a.txt"), "v1\nfeature\n")
		runCmd(t, dir, "git", "add", "a.txt")
		runCmd(t, dir, "git", "commit", "-m", "feature change")

		baseDiff, err := BaseDiff(baseBranch)
		if err != nil {
			t.Fatalf("BaseDiff failed: %v", err)
		}
		if !strings.Contains(baseDiff, "feature") {
			t.Fatalf("expected base diff to include feature change, got: %s", baseDiff)
		}
		compareDiff, err := CompareDiff(baseBranch, "HEAD", []string{"a.txt"})
		if err != nil {
			t.Fatalf("CompareDiff(revs) failed: %v", err)
		}
		if !strings.Contains(compareDiff, "feature") {
			t.Fatalf("expected compare diff to include feature change, got: %s", compareDiff)
		}
		changed, err := BaseChangedFiles(baseBranch)
		if err != nil {
			t.Fatalf("BaseChangedFiles failed: %v", err)
		}
		if len(changed) == 0 || changed[0] != "a.txt" {
			t.Fatalf("unexpected changed files: %v", changed)
		}

		tracked, err := TrackedFiles()
		if err != nil {
			t.Fatalf("TrackedFiles failed: %v", err)
		}
		if len(tracked) == 0 {
			t.Fatalf("expected tracked files")
		}

		split := splitNonEmptyLines("a\n\nb\n")
		if len(split) != 2 || split[0] != "a" || split[1] != "b" {
			t.Fatalf("unexpected splitNonEmptyLines output: %v", split)
		}
		if _, err := CompareDiff("", "", nil); err == nil {
			t.Fatalf("expected CompareDiff empty target error")
		}
	})
}

func TestRevisionCheckoutResetAndRebaseHelpers(t *testing.T) {
	withTempRepo(t, func(dir string) {
		writeFile(t, filepath.Join(dir, "a.txt"), "base\n")
		runCmd(t, dir, "git", "add", "a.txt")
		runCmd(t, dir, "git", "commit", "-m", "base")

		rev1, err := ResolveRevision("HEAD")
		if err != nil {
			t.Fatalf("ResolveRevision rev1 failed: %v", err)
		}

		writeFile(t, filepath.Join(dir, "a.txt"), "second\n")
		runCmd(t, dir, "git", "add", "a.txt")
		runCmd(t, dir, "git", "commit", "-m", "second")

		rev2, err := ResolveRevision("HEAD")
		if err != nil {
			t.Fatalf("ResolveRevision rev2 failed: %v", err)
		}
		if rev1 == rev2 {
			t.Fatalf("expected different revisions after second commit")
		}

		if err := HardReset(rev1); err != nil {
			t.Fatalf("HardReset failed: %v", err)
		}
		content, err := ReadFile("a.txt")
		if err != nil {
			t.Fatalf("ReadFile failed: %v", err)
		}
		if strings.TrimSpace(content) != "base" {
			t.Fatalf("unexpected content after reset: %q", content)
		}

		baseBranch, err := CurrentBranch()
		if err != nil {
			t.Fatalf("CurrentBranch failed: %v", err)
		}
		if err := CheckoutBranch("topic", "", false); err != nil {
			t.Fatalf("CheckoutBranch topic failed: %v", err)
		}
		writeFile(t, filepath.Join(dir, "a.txt"), "topic\n")
		runCmd(t, dir, "git", "add", "a.txt")
		runCmd(t, dir, "git", "commit", "-m", "topic change")

		if err := CheckoutExistingBranch(baseBranch); err != nil {
			t.Fatalf("CheckoutExistingBranch failed: %v", err)
		}
		if err := CheckoutFilesFrom("topic", []string{"a.txt"}); err != nil {
			t.Fatalf("CheckoutFilesFrom failed: %v", err)
		}
		fromTopic, err := ReadFile("a.txt")
		if err != nil {
			t.Fatalf("ReadFile after CheckoutFilesFrom failed: %v", err)
		}
		if strings.TrimSpace(fromTopic) != "topic" {
			t.Fatalf("expected topic version after checkout-files-from, got %q", fromTopic)
		}

		clean, err := IsWorkingTreeClean()
		if err != nil {
			t.Fatalf("IsWorkingTreeClean failed: %v", err)
		}
		if clean {
			t.Fatalf("expected dirty tree after checkout-files-from")
		}
		if err := HardReset("HEAD"); err != nil {
			t.Fatalf("HardReset HEAD failed: %v", err)
		}
		clean, err = IsWorkingTreeClean()
		if err != nil {
			t.Fatalf("IsWorkingTreeClean after reset failed: %v", err)
		}
		if !clean {
			t.Fatalf("expected clean tree after reset")
		}

		if !pathExists(filepath.Join(dir, "a.txt")) {
			t.Fatalf("expected pathExists true for real file")
		}
		if pathExists(filepath.Join(dir, "does-not-exist.txt")) {
			t.Fatalf("expected pathExists false for missing file")
		}

		if err := RunGitStreaming("status", "--short"); err != nil {
			t.Fatalf("RunGitStreaming failed: %v", err)
		}

		// Rebase start/continue path.
		if err := CheckoutBranch("rebase-topic", baseBranch, false); err != nil {
			t.Fatalf("CheckoutBranch rebase-topic failed: %v", err)
		}
		writeFile(t, filepath.Join(dir, "a.txt"), "rebase topic\n")
		runCmd(t, dir, "git", "add", "a.txt")
		runCmd(t, dir, "git", "commit", "-m", "rebase topic change")

		if err := CheckoutExistingBranch(baseBranch); err != nil {
			t.Fatalf("checkout base failed: %v", err)
		}
		writeFile(t, filepath.Join(dir, "a.txt"), "rebase base\n")
		runCmd(t, dir, "git", "add", "a.txt")
		runCmd(t, dir, "git", "commit", "-m", "rebase base change")

		if err := CheckoutExistingBranch("rebase-topic"); err != nil {
			t.Fatalf("checkout rebase-topic failed: %v", err)
		}
		if err := RebaseStart(baseBranch); err == nil {
			t.Fatalf("expected rebase conflict error")
		}
		inProgress, err := RebaseInProgress()
		if err != nil {
			t.Fatalf("RebaseInProgress failed: %v", err)
		}
		if !inProgress {
			t.Fatalf("expected rebase in progress")
		}

		writeFile(t, filepath.Join(dir, "a.txt"), "resolved rebase\n")
		if err := StageFiles([]string{"a.txt"}); err != nil {
			t.Fatalf("StageFiles failed: %v", err)
		}
		if err := RebaseContinue(); err != nil {
			t.Fatalf("RebaseContinue failed: %v", err)
		}
		inProgress, err = RebaseInProgress()
		if err != nil {
			t.Fatalf("RebaseInProgress after continue failed: %v", err)
		}
		if inProgress {
			t.Fatalf("expected rebase not in progress after continue")
		}

		// Rebase abort path.
		if err := CheckoutBranch("rebase-abort-topic", baseBranch, false); err != nil {
			t.Fatalf("CheckoutBranch rebase-abort-topic failed: %v", err)
		}
		writeFile(t, filepath.Join(dir, "a.txt"), "abort topic\n")
		runCmd(t, dir, "git", "add", "a.txt")
		runCmd(t, dir, "git", "commit", "-m", "abort topic change")

		if err := CheckoutExistingBranch(baseBranch); err != nil {
			t.Fatalf("checkout base for abort failed: %v", err)
		}
		writeFile(t, filepath.Join(dir, "a.txt"), "abort base\n")
		runCmd(t, dir, "git", "add", "a.txt")
		runCmd(t, dir, "git", "commit", "-m", "abort base change")

		if err := CheckoutExistingBranch("rebase-abort-topic"); err != nil {
			t.Fatalf("checkout rebase-abort-topic failed: %v", err)
		}
		if err := RebaseStart(baseBranch); err == nil {
			t.Fatalf("expected rebase conflict error (abort path)")
		}
		if err := RebaseAbort(); err != nil {
			t.Fatalf("RebaseAbort failed: %v", err)
		}
		inProgress, err = RebaseInProgress()
		if err != nil {
			t.Fatalf("RebaseInProgress after abort failed: %v", err)
		}
		if inProgress {
			t.Fatalf("expected no rebase in progress after abort")
		}
	})
}

func TestPatchCommitAndSearchHelpers(t *testing.T) {
	withTempRepo(t, func(dir string) {
		writeFile(t, filepath.Join(dir, "a.txt"), "hello\n")
		runCmd(t, dir, "git", "add", "a.txt")
		runCmd(t, dir, "git", "commit", "-m", "init")

		patch := `diff --git a/a.txt b/a.txt
--- a/a.txt
+++ b/a.txt
@@ -1 +1 @@
-hello
+hi
`
		if err := ApplyPatchCheck(patch); err != nil {
			t.Fatalf("ApplyPatchCheck failed: %v", err)
		}
		if err := ApplyPatch3Way(patch); err != nil {
			t.Fatalf("ApplyPatch3Way failed: %v", err)
		}
		if err := StageFiles([]string{"a.txt"}); err != nil {
			t.Fatalf("StageFiles failed: %v", err)
		}
		if err := Commit("feat: update greeting"); err != nil {
			t.Fatalf("Commit failed: %v", err)
		}

		writeFile(t, filepath.Join(dir, "a.txt"), "hi\nMarkerWord\n")
		if err := StageFiles([]string{"a.txt"}); err != nil {
			t.Fatalf("StageFiles marker failed: %v", err)
		}
		if err := CommitMessage("docs: add marker\n\n- include MarkerWord"); err != nil {
			t.Fatalf("CommitMessage failed: %v", err)
		}

		show, err := ShowCommit("HEAD")
		if err != nil {
			t.Fatalf("ShowCommit failed: %v", err)
		}
		if !strings.Contains(show, "docs: add marker") {
			t.Fatalf("expected ShowCommit output to include last commit message")
		}

		recent, err := RecentCommits(5)
		if err != nil {
			t.Fatalf("RecentCommits failed: %v", err)
		}
		if !strings.Contains(recent, "docs: add marker") {
			t.Fatalf("expected RecentCommits to include docs commit, got: %s", recent)
		}

		history, err := FileHistory("a.txt", 5)
		if err != nil {
			t.Fatalf("FileHistory failed: %v", err)
		}
		if !strings.Contains(history, "docs: add marker") {
			t.Fatalf("expected FileHistory to include docs commit, got: %s", history)
		}

		pickaxe, err := PickaxeHistory("MarkerWord", 5)
		if err != nil {
			t.Fatalf("PickaxeHistory failed: %v", err)
		}
		if !strings.Contains(pickaxe, "docs: add marker") {
			t.Fatalf("expected PickaxeHistory to include docs commit, got: %s", pickaxe)
		}

		grepOut, err := GrepSymbol("MarkerWord")
		if err != nil {
			t.Fatalf("GrepSymbol failed: %v", err)
		}
		if !strings.Contains(grepOut, "MarkerWord") {
			t.Fatalf("expected grep output to include MarkerWord, got: %s", grepOut)
		}

		wordOut, err := GrepWordSymbol("MarkerWord")
		if err != nil {
			t.Fatalf("GrepWordSymbol failed: %v", err)
		}
		if !strings.Contains(wordOut, "MarkerWord") {
			t.Fatalf("expected word grep output to include MarkerWord, got: %s", wordOut)
		}

		noHit, err := GrepWordSymbol("NoSuchWord")
		if err != nil {
			t.Fatalf("GrepWordSymbol no-hit failed: %v", err)
		}
		if strings.TrimSpace(noHit) != "" {
			t.Fatalf("expected empty grep output for no-hit, got: %q", noHit)
		}
	})
}

func TestConflictPathTypeHelpers(t *testing.T) {
	withTempRepo(t, func(dir string) {
		writeFile(t, filepath.Join(dir, "a.txt"), "x\n")
		runCmd(t, dir, "git", "add", "a.txt")
		runCmd(t, dir, "git", "commit", "-m", "init")

		if IsSubmodulePath("a.txt") {
			t.Fatalf("did not expect regular file to be detected as submodule")
		}

		if runtime.GOOS == "windows" {
			t.Skip("symlink behavior can require elevated privileges on windows")
		}
		link := filepath.Join(dir, "a-link.txt")
		runCmd(t, dir, "ln", "-s", "a.txt", "a-link.txt")
		if !IsSymlinkPath(link) {
			t.Fatalf("expected symlink path detection")
		}
		if IsSymlinkPath(filepath.Join(dir, "a.txt")) {
			t.Fatalf("did not expect regular file to be symlink")
		}
	})
}

func TestBisectRunWrapperIntegration(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("integration command is POSIX shell-specific")
	}
	withTempRepo(t, func(dir string) {
		writeFile(t, filepath.Join(dir, "state.txt"), "good\n")
		runCmd(t, dir, "git", "add", "state.txt")
		runCmd(t, dir, "git", "commit", "-m", "good state")
		good := gitRev(t, dir)

		writeFile(t, filepath.Join(dir, "state.txt"), "bad\n")
		runCmd(t, dir, "git", "add", "state.txt")
		runCmd(t, dir, "git", "commit", "-m", "bad state")
		bad := gitRev(t, dir)

		firstBad, logOut, err := BisectRun(good, bad, `v=$(cat state.txt); if [ "$v" = "good" ]; then exit 0; fi; exit 1`)
		if err != nil {
			t.Fatalf("BisectRun failed: %v", err)
		}
		if firstBad == "" {
			t.Fatalf("expected non-empty first bad commit")
		}
		if !strings.HasPrefix(bad, firstBad) && !strings.HasPrefix(firstBad, bad) {
			t.Fatalf("expected first bad %q to match bad commit %q", firstBad, bad)
		}
		if !strings.Contains(logOut, "git bisect start") {
			t.Fatalf("expected bisect log output, got: %s", logOut)
		}
	})
}
