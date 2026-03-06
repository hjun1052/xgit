package gitutil

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestStagedDiff(t *testing.T) {
	withTempRepo(t, func(dir string) {
		writeFile(t, filepath.Join(dir, "a.txt"), "hello\n")
		runCmd(t, dir, "git", "add", "a.txt")
		runCmd(t, dir, "git", "commit", "-m", "init")

		writeFile(t, filepath.Join(dir, "a.txt"), "hello\nworld\n")
		runCmd(t, dir, "git", "add", "a.txt")

		diff, err := StagedDiff()
		if err != nil {
			t.Fatalf("staged diff failed: %v", err)
		}
		if !strings.Contains(diff, "+world") {
			t.Fatalf("expected staged diff to include +world, got: %s", diff)
		}
	})
}

func TestConflictedFiles(t *testing.T) {
	withTempRepo(t, func(dir string) {
		writeFile(t, filepath.Join(dir, "a.txt"), "base\n")
		runCmd(t, dir, "git", "add", "a.txt")
		runCmd(t, dir, "git", "commit", "-m", "base")

		runCmd(t, dir, "git", "checkout", "-b", "feature")
		writeFile(t, filepath.Join(dir, "a.txt"), "feature\n")
		runCmd(t, dir, "git", "commit", "-am", "feature change")

		runCmd(t, dir, "git", "checkout", "-")
		writeFile(t, filepath.Join(dir, "a.txt"), "main\n")
		runCmd(t, dir, "git", "commit", "-am", "main change")

		cmd := exec.Command("git", "merge", "feature")
		cmd.Dir = dir
		_ = cmd.Run() // expected conflict

		files, err := ConflictedFiles()
		if err != nil {
			t.Fatalf("conflicted files failed: %v", err)
		}
		if len(files) == 0 || files[0] != "a.txt" {
			t.Fatalf("expected conflict in a.txt, got: %#v", files)
		}

		_ = runCmdE(dir, "git", "merge", "--abort")
	})
}

func TestStageFilesResolvesConflictEntry(t *testing.T) {
	withTempRepo(t, func(dir string) {
		writeFile(t, filepath.Join(dir, "a.txt"), "base\n")
		runCmd(t, dir, "git", "add", "a.txt")
		runCmd(t, dir, "git", "commit", "-m", "base")

		runCmd(t, dir, "git", "checkout", "-b", "feature")
		writeFile(t, filepath.Join(dir, "a.txt"), "feature\n")
		runCmd(t, dir, "git", "commit", "-am", "feature change")

		runCmd(t, dir, "git", "checkout", "-")
		writeFile(t, filepath.Join(dir, "a.txt"), "main\n")
		runCmd(t, dir, "git", "commit", "-am", "main change")

		cmd := exec.Command("git", "merge", "feature")
		cmd.Dir = dir
		_ = cmd.Run() // expected conflict
		t.Cleanup(func() { _ = runCmdE(dir, "git", "merge", "--abort") })

		writeFile(t, filepath.Join(dir, "a.txt"), "resolved\n")
		if err := StageFiles([]string{"a.txt"}); err != nil {
			t.Fatalf("stage files failed: %v", err)
		}

		files, err := ConflictedFiles()
		if err != nil {
			t.Fatalf("conflicted files failed: %v", err)
		}
		if len(files) != 0 {
			t.Fatalf("expected no conflicted files after staging resolution, got: %v", files)
		}
	})
}

func TestCommitHistory(t *testing.T) {
	withTempRepo(t, func(dir string) {
		writeFile(t, filepath.Join(dir, "a.txt"), "v1\n")
		runCmd(t, dir, "git", "add", "a.txt")
		runCmd(t, dir, "git", "commit", "-m", "history: one")

		writeFile(t, filepath.Join(dir, "a.txt"), "v2\n")
		runCmd(t, dir, "git", "commit", "-am", "history: two")

		all, err := CommitHistory(10, "")
		if err != nil {
			t.Fatalf("commit history failed: %v", err)
		}
		if !strings.Contains(all, "history: one") || !strings.Contains(all, "history: two") {
			t.Fatalf("expected both commits in history, got: %s", all)
		}

		latestOnly, err := CommitHistory(10, "HEAD~1..HEAD")
		if err != nil {
			t.Fatalf("commit history with range failed: %v", err)
		}
		if !strings.Contains(latestOnly, "history: two") {
			t.Fatalf("expected latest commit in ranged history, got: %s", latestOnly)
		}
		if strings.Contains(latestOnly, "history: one") {
			t.Fatalf("did not expect older commit in ranged history, got: %s", latestOnly)
		}
	})
}

func TestIsWorkingTreeClean(t *testing.T) {
	withTempRepo(t, func(dir string) {
		writeFile(t, filepath.Join(dir, "a.txt"), "hello\n")
		runCmd(t, dir, "git", "add", "a.txt")
		runCmd(t, dir, "git", "commit", "-m", "init")

		clean, err := IsWorkingTreeClean()
		if err != nil {
			t.Fatalf("is working tree clean failed: %v", err)
		}
		if !clean {
			t.Fatalf("expected clean repo")
		}

		writeFile(t, filepath.Join(dir, "a.txt"), "changed\n")
		clean, err = IsWorkingTreeClean()
		if err != nil {
			t.Fatalf("is working tree clean failed: %v", err)
		}
		if clean {
			t.Fatalf("expected dirty repo after modification")
		}
	})
}

func TestCurrentBranch(t *testing.T) {
	withTempRepo(t, func(dir string) {
		writeFile(t, filepath.Join(dir, "a.txt"), "hello\n")
		runCmd(t, dir, "git", "add", "a.txt")
		runCmd(t, dir, "git", "commit", "-m", "init")

		branch, err := CurrentBranch()
		if err != nil {
			t.Fatalf("current branch failed: %v", err)
		}
		if branch == "" {
			t.Fatalf("expected non-empty branch")
		}
	})
}

func TestRunGitWithEnv(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses shell script shim")
	}

	tmp := t.TempDir()
	binDir := filepath.Join(tmp, "bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatalf("mkdir bin: %v", err)
	}
	gitShim := filepath.Join(binDir, "git")
	shim := "#!/usr/bin/env sh\n" +
		"echo \"args:$*\"\n" +
		"echo \"env:$XGIT_TEST_ENV\"\n"
	if err := os.WriteFile(gitShim, []byte(shim), 0o755); err != nil {
		t.Fatalf("write git shim: %v", err)
	}

	oldPath := os.Getenv("PATH")
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+oldPath)

	out, err := runGitWithEnv([]string{"XGIT_TEST_ENV=ok"}, "status", "--short")
	if err != nil {
		t.Fatalf("runGitWithEnv failed: %v", err)
	}
	if !strings.Contains(out, "args:status --short") {
		t.Fatalf("expected args in output, got: %s", out)
	}
	if !strings.Contains(out, "env:ok") {
		t.Fatalf("expected env in output, got: %s", out)
	}
}

func withTempRepo(t *testing.T, fn func(dir string)) {
	t.Helper()
	dir := t.TempDir()
	runCmd(t, dir, "git", "init")
	runCmd(t, dir, "git", "config", "user.email", "test@example.com")
	runCmd(t, dir, "git", "config", "user.name", "Test User")

	oldwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatalf("chdir: %v", err)
	}
	t.Cleanup(func() { _ = os.Chdir(oldwd) })

	fn(dir)
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func runCmd(t *testing.T, dir string, name string, args ...string) {
	t.Helper()
	if err := runCmdE(dir, name, args...); err != nil {
		t.Fatalf("%s %v failed: %v", name, args, err)
	}
}

func runCmdE(dir string, name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
