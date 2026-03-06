package gitutil

import (
	"os/exec"
	"testing"
)

func TestConflictStatuses_RenameRename(t *testing.T) {
	withTempRepo(t, func(dir string) {
		writeFile(t, dir+"/f.txt", "base\n")
		runCmd(t, dir, "git", "add", "f.txt")
		runCmd(t, dir, "git", "commit", "-m", "base")

		runCmd(t, dir, "git", "checkout", "-b", "ren-a")
		runCmd(t, dir, "git", "mv", "f.txt", "fa.txt")
		runCmd(t, dir, "git", "commit", "-m", "rename A")

		runCmd(t, dir, "git", "checkout", "master")
		runCmd(t, dir, "git", "checkout", "-b", "ren-b")
		runCmd(t, dir, "git", "mv", "f.txt", "fb.txt")
		runCmd(t, dir, "git", "commit", "-m", "rename B")

		runCmd(t, dir, "git", "checkout", "master")
		runCmd(t, dir, "git", "merge", "ren-a")

		cmd := exec.Command("git", "merge", "ren-b")
		cmd.Dir = dir
		_ = cmd.Run() // expected conflict
		t.Cleanup(func() {
			_ = runCmdE(dir, "git", "merge", "--abort")
		})

		statuses, err := ConflictStatuses()
		if err != nil {
			t.Fatalf("conflict statuses failed: %v", err)
		}

		if statuses["f.txt"] != "DD" {
			t.Fatalf("expected DD for f.txt, got %q", statuses["f.txt"])
		}
		if statuses["fa.txt"] != "AU" {
			t.Fatalf("expected AU for fa.txt, got %q", statuses["fa.txt"])
		}
		if statuses["fb.txt"] != "UA" {
			t.Fatalf("expected UA for fb.txt, got %q", statuses["fb.txt"])
		}
	})
}

func TestConflictStatuses_RenameDelete(t *testing.T) {
	withTempRepo(t, func(dir string) {
		writeFile(t, dir+"/f.txt", "base\n")
		runCmd(t, dir, "git", "add", "f.txt")
		runCmd(t, dir, "git", "commit", "-m", "base")

		runCmd(t, dir, "git", "checkout", "-b", "ren-branch")
		runCmd(t, dir, "git", "mv", "f.txt", "fr.txt")
		runCmd(t, dir, "git", "commit", "-m", "rename")

		runCmd(t, dir, "git", "checkout", "master")
		runCmd(t, dir, "git", "rm", "f.txt")
		runCmd(t, dir, "git", "commit", "-m", "delete")

		cmd := exec.Command("git", "merge", "ren-branch")
		cmd.Dir = dir
		_ = cmd.Run() // expected conflict
		t.Cleanup(func() {
			_ = runCmdE(dir, "git", "merge", "--abort")
		})

		statuses, err := ConflictStatuses()
		if err != nil {
			t.Fatalf("conflict statuses failed: %v", err)
		}
		if statuses["fr.txt"] != "DU" {
			t.Fatalf("expected DU for fr.txt, got %q", statuses["fr.txt"])
		}
	})
}

func TestConflictStatuses_RenameRenameTwoToOne(t *testing.T) {
	withTempRepo(t, func(dir string) {
		writeFile(t, dir+"/a.txt", "a\n")
		writeFile(t, dir+"/b.txt", "b\n")
		runCmd(t, dir, "git", "add", "a.txt", "b.txt")
		runCmd(t, dir, "git", "commit", "-m", "base")

		runCmd(t, dir, "git", "checkout", "-b", "branch-a")
		runCmd(t, dir, "git", "mv", "a.txt", "c.txt")
		runCmd(t, dir, "git", "commit", "-m", "a to c")

		runCmd(t, dir, "git", "checkout", "master")
		runCmd(t, dir, "git", "checkout", "-b", "branch-b")
		runCmd(t, dir, "git", "mv", "b.txt", "c.txt")
		runCmd(t, dir, "git", "commit", "-m", "b to c")

		runCmd(t, dir, "git", "checkout", "master")
		runCmd(t, dir, "git", "merge", "branch-a")

		cmd := exec.Command("git", "merge", "branch-b")
		cmd.Dir = dir
		_ = cmd.Run() // expected conflict
		t.Cleanup(func() {
			_ = runCmdE(dir, "git", "merge", "--abort")
		})

		statuses, err := ConflictStatuses()
		if err != nil {
			t.Fatalf("conflict statuses failed: %v", err)
		}
		if statuses["c.txt"] != "AA" {
			t.Fatalf("expected AA for c.txt, got %q", statuses["c.txt"])
		}
	})
}
