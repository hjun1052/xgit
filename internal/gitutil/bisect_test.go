package gitutil

import (
	"os/exec"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

func TestParseBisectResultFirstBad(t *testing.T) {
	out := `some logs
abc1234 is the first bad commit
more logs`
	firstBad, candidates := parseBisectResult(out)
	if firstBad != "abc1234" {
		t.Fatalf("expected abc1234, got %q", firstBad)
	}
	if len(candidates) != 0 {
		t.Fatalf("expected no candidates, got %v", candidates)
	}
}

func TestParseBisectResultAmbiguous(t *testing.T) {
	out := `first bad commit could be any of:
aaa1111
bbb2222
We cannot bisect more!`
	firstBad, candidates := parseBisectResult(out)
	if firstBad != "" {
		t.Fatalf("expected empty firstBad, got %q", firstBad)
	}
	want := []string{"aaa1111", "bbb2222"}
	if !reflect.DeepEqual(candidates, want) {
		t.Fatalf("expected %v, got %v", want, candidates)
	}
}

func TestParseBisectSkipCount(t *testing.T) {
	log := "git bisect start\n" +
		"git bisect skip aaaaaaa\n" +
		"git bisect skip bbbbbbb\n"
	if got := parseBisectSkipCount(log); got != 2 {
		t.Fatalf("expected skip count 2, got %d", got)
	}
}

func TestFlakyBisectScriptContainsMajorityLogic(t *testing.T) {
	s := flakyBisectScript(3)
	if !strings.Contains(s, "pass") || !strings.Contains(s, "fail") {
		t.Fatalf("expected pass/fail logic in script")
	}
	if !strings.Contains(s, "exit 125") {
		t.Fatalf("expected skip exit logic")
	}
}

func TestFlakyBisectScriptWindowsContainsMajorityLogic(t *testing.T) {
	s := flakyBisectScriptWindows(3)
	if !strings.Contains(strings.ToLower(s), "lastexitcode") {
		t.Fatalf("expected powershell exit code handling")
	}
	if !strings.Contains(s, "exit 125") {
		t.Fatalf("expected skip exit logic")
	}
}

func TestBisectRunCommandUsesPlatformShell(t *testing.T) {
	cmd, err := bisectRunCommand("echo hi", 1, true)
	if err != nil {
		t.Fatalf("bisectRunCommand failed: %v", err)
	}
	got := strings.Join(cmd.Args, " ")
	if runtime.GOOS == "windows" {
		if !strings.Contains(got, "cmd /C") {
			t.Fatalf("expected windows cmd shell, got %q", got)
		}
		return
	}
	if !strings.Contains(got, "sh -lc") {
		t.Fatalf("expected sh shell, got %q", got)
	}
}

func TestBisectRunCommandNoShell(t *testing.T) {
	cmd, err := bisectRunCommand("go test ./...", 1, false)
	if err != nil {
		t.Fatalf("bisectRunCommand failed: %v", err)
	}
	got := strings.Join(cmd.Args, " ")
	if strings.Contains(got, "sh -lc") || strings.Contains(got, "cmd /C") {
		t.Fatalf("did not expect shell wrapper, got %q", got)
	}
}

func TestBisectRunCommandNoShellRejectsOperators(t *testing.T) {
	_, err := bisectRunCommand("echo hi && exit 1", 1, false)
	if err == nil {
		t.Fatalf("expected shell-operator rejection")
	}
}

func TestBisectRunDetailedAmbiguousWithSkipIntegration(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("integration test uses POSIX shell snippet")
	}

	withTempRepo(t, func(dir string) {
		writeFile(t, dir+"/state.txt", "good\n")
		runCmd(t, dir, "git", "add", "state.txt")
		runCmd(t, dir, "git", "commit", "-m", "good state")
		good := gitRev(t, dir)

		writeFile(t, dir+"/state.txt", "skip\n")
		runCmd(t, dir, "git", "commit", "-am", "skip state")
		skip := gitRev(t, dir)

		writeFile(t, dir+"/state.txt", "bad\n")
		runCmd(t, dir, "git", "commit", "-am", "bad state")
		bad := gitRev(t, dir)

		testCmd := `v=$(cat state.txt); if [ "$v" = "good" ]; then exit 0; fi; if [ "$v" = "skip" ]; then exit 125; fi; exit 1`
		result, err := BisectRunDetailed(good, bad, testCmd, BisectOptions{FlakyRetries: 1, AllowShellCommands: true})
		if err != nil {
			t.Fatalf("bisect run detailed failed: %v", err)
		}
		if !result.Ambiguous {
			t.Fatalf("expected ambiguous result when skipped commit is in range")
		}
		if result.SkipCount == 0 {
			t.Fatalf("expected skip count > 0")
		}
		if len(result.CandidateCommits) == 0 {
			t.Fatalf("expected candidate commits")
		}
		if !containsCommitPrefix(result.CandidateCommits, skip) {
			t.Fatalf("expected skipped commit %s in candidates: %v", skip, result.CandidateCommits)
		}
	})
}

func gitRev(t *testing.T, dir string) string {
	t.Helper()
	cmd := exec.Command("git", "rev-parse", "HEAD")
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git rev-parse failed: %v", err)
	}
	return strings.TrimSpace(string(out))
}

func containsCommitPrefix(commits []string, fullHash string) bool {
	for _, c := range commits {
		if strings.HasPrefix(fullHash, c) || strings.HasPrefix(c, fullHash) {
			return true
		}
	}
	return false
}
