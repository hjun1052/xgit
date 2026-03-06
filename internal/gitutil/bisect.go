package gitutil

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"

	"github.com/hjun1052/xgit/internal/cmdparse"
)

type BisectOptions struct {
	FlakyRetries       int
	AllowShellCommands bool
}

type BisectResult struct {
	FirstBad         string
	CandidateCommits []string
	Ambiguous        bool
	SkipCount        int
	FlakyRetries     int
	Log              string
	Output           string
}

func BisectRunDetailed(goodRev, badRev, testCmd string, opts BisectOptions) (BisectResult, error) {
	if opts.FlakyRetries <= 0 {
		opts.FlakyRetries = 1
	}

	if _, err := runGit("bisect", "start"); err != nil {
		return BisectResult{}, err
	}
	resetNeeded := true
	defer func() {
		if resetNeeded {
			_, _ = runGit("bisect", "reset")
		}
	}()

	if _, err := runGit("bisect", "bad", badRev); err != nil {
		return BisectResult{}, err
	}
	if _, err := runGit("bisect", "good", goodRev); err != nil {
		return BisectResult{}, err
	}

	cmd, err := bisectRunCommand(testCmd, opts.FlakyRetries, opts.AllowShellCommands)
	if err != nil {
		return BisectResult{}, err
	}
	if opts.FlakyRetries > 1 {
		cmd.Env = append(os.Environ(), "XGIT_BISECT_TEST_CMD="+testCmd, "XGIT_FLAKY_RETRIES="+strconv.Itoa(opts.FlakyRetries))
	}
	var output bytes.Buffer
	cmd.Stdout = &output
	cmd.Stderr = &output
	_ = cmd.Run()

	logOut, _ := runGit("bisect", "log")
	resultText := output.String()

	firstBad, candidates := parseBisectResult(resultText)

	_, _ = runGit("bisect", "reset")
	resetNeeded = false

	if firstBad == "" && len(candidates) == 0 {
		return BisectResult{}, fmt.Errorf("could not parse bisect result from output")
	}

	return BisectResult{
		FirstBad:         firstBad,
		CandidateCommits: candidates,
		Ambiguous:        firstBad == "" && len(candidates) > 0,
		SkipCount:        parseBisectSkipCount(logOut),
		FlakyRetries:     opts.FlakyRetries,
		Log:              logOut,
		Output:           resultText,
	}, nil
}

func bisectRunCommand(testCmd string, flakyRetries int, allowShell bool) (*exec.Cmd, error) {
	if flakyRetries <= 1 {
		if allowShell {
			if runtime.GOOS == "windows" {
				return exec.Command("git", "bisect", "run", "cmd", "/C", testCmd), nil
			}
			return exec.Command("git", "bisect", "run", "sh", "-lc", testCmd), nil
		}
		args, err := parseCommandForBisect(testCmd)
		if err != nil {
			return nil, err
		}
		return exec.Command("git", append([]string{"bisect", "run"}, args...)...), nil
	}

	if !allowShell {
		return nil, fmt.Errorf("flaky-retries > 1 requires shell-enabled command execution")
	}
	if runtime.GOOS == "windows" {
		return exec.Command("git", "bisect", "run", "powershell", "-NoProfile", "-Command", flakyBisectScriptWindows(flakyRetries)), nil
	}
	return exec.Command("git", "bisect", "run", "sh", "-lc", flakyBisectScript(flakyRetries)), nil
}

func parseCommandForBisect(testCmd string) ([]string, error) {
	args, err := cmdparse.ParseWords(testCmd)
	if err != nil {
		return nil, fmt.Errorf("invalid bisect test command: %w", err)
	}
	if len(args) == 0 {
		return nil, fmt.Errorf("empty bisect test command")
	}
	if cmdparse.HasShellOperators(args) {
		return nil, fmt.Errorf("bisect test command uses shell operators; enable shell mode with `xgit config set allow-shell on`")
	}
	return args, nil
}

func BisectRun(goodRev, badRev, testCmd string) (string, string, error) {
	result, err := BisectRunDetailed(goodRev, badRev, testCmd, BisectOptions{FlakyRetries: 1, AllowShellCommands: true})
	if err != nil {
		return "", "", err
	}
	if result.FirstBad == "" {
		return "", result.Log, fmt.Errorf("bisect result is ambiguous; candidates: %v", result.CandidateCommits)
	}
	return result.FirstBad, result.Log, nil
}

func parseBisectResult(output string) (firstBad string, candidates []string) {
	reFirst := regexp.MustCompile(`([0-9a-f]{7,40}) is the first bad commit`)
	if match := reFirst.FindStringSubmatch(output); len(match) > 1 {
		return match[1], nil
	}

	if !strings.Contains(output, "first bad commit could be any of") {
		return "", nil
	}

	reHash := regexp.MustCompile(`\b[0-9a-f]{7,40}\b`)
	seen := map[string]struct{}{}
	for _, line := range strings.Split(output, "\n") {
		if strings.Contains(line, "first bad commit could be any of") {
			continue
		}
		for _, hash := range reHash.FindAllString(line, -1) {
			if _, ok := seen[hash]; ok {
				continue
			}
			seen[hash] = struct{}{}
			candidates = append(candidates, hash)
		}
	}
	sort.Strings(candidates)
	return "", candidates
}

func parseBisectSkipCount(log string) int {
	count := 0
	for _, line := range strings.Split(log, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "git bisect skip ") {
			count++
		}
	}
	return count
}

func flakyBisectScript(retries int) string {
	return fmt.Sprintf(`
max_retries="${XGIT_FLAKY_RETRIES:-%d}"
pass=0
fail=0
i=1
while [ "$i" -le "$max_retries" ]; do
  sh -lc "$XGIT_BISECT_TEST_CMD"
  code=$?
  if [ "$code" -eq 125 ]; then
    exit 125
  fi
  if [ "$code" -eq 0 ]; then
    pass=$((pass+1))
  else
    fail=$((fail+1))
  fi
  i=$((i+1))
done
if [ "$pass" -gt "$fail" ]; then
  exit 0
fi
if [ "$fail" -gt "$pass" ]; then
  exit 1
fi
exit 125
`, retries)
}

func flakyBisectScriptWindows(retries int) string {
	return fmt.Sprintf(`
$maxRetries = [int]($env:XGIT_FLAKY_RETRIES)
if ($maxRetries -le 0) { $maxRetries = %d }
$pass = 0
$fail = 0
for ($i = 0; $i -lt $maxRetries; $i++) {
  cmd /C $env:XGIT_BISECT_TEST_CMD
  $code = $LASTEXITCODE
  if ($code -eq 125) { exit 125 }
  if ($code -eq 0) { $pass++ } else { $fail++ }
}
if ($pass -gt $fail) { exit 0 }
if ($fail -gt $pass) { exit 1 }
exit 125
`, retries)
}
