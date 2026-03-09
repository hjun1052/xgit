package gitutil

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func runGit(args ...string) (string, error) {
	return runGitWithEnv(nil, args...)
}

func runGitWithEnv(extraEnv []string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	if len(extraEnv) > 0 {
		cmd.Env = append(os.Environ(), extraEnv...)
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return "", fmt.Errorf("git %s failed: %s", strings.Join(args, " "), msg)
	}
	return stdout.String(), nil
}

func RunGitStreaming(args ...string) error {
	cmd := exec.Command("git", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func EnsureRepository() error {
	_, err := runGit("rev-parse", "--show-toplevel")
	return err
}

func StagedDiff() (string, error) {
	return runGit("diff", "--staged")
}

func WorkingDiff() (string, error) {
	return runGit("diff", "HEAD")
}

func RangeDiff(r string) (string, error) {
	if strings.TrimSpace(r) == "" {
		return "", errors.New("range is empty")
	}
	return runGit("diff", r)
}

func CompareDiff(left, right string, paths []string) (string, error) {
	left = strings.TrimSpace(left)
	right = strings.TrimSpace(right)
	if left == "" && right == "" {
		return "", errors.New("comparison target is empty")
	}

	args := []string{"diff"}
	switch {
	case left != "" && right != "":
		args = append(args, left, right)
	case left != "":
		if strings.Contains(left, "..") {
			args = append(args, left)
		} else {
			args = append(args, left, "HEAD")
		}
	default:
		args = append(args, "HEAD", right)
	}

	if len(paths) > 0 {
		args = append(args, "--")
		args = append(args, paths...)
	}
	return runGit(args...)
}

func BaseDiff(base string) (string, error) {
	if strings.TrimSpace(base) == "" {
		base = "main"
	}
	return runGit("diff", fmt.Sprintf("%s...HEAD", base))
}

func BaseChangedFiles(base string) ([]string, error) {
	if strings.TrimSpace(base) == "" {
		base = "main"
	}
	out, err := runGit("diff", "--name-only", fmt.Sprintf("%s...HEAD", base))
	if err != nil {
		return nil, err
	}
	return splitNonEmptyLines(out), nil
}

func ConflictedFiles() ([]string, error) {
	out, err := runGit("diff", "--name-only", "--diff-filter=U")
	if err != nil {
		return nil, err
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	var files []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			files = append(files, line)
		}
	}
	return files, nil
}

func ReadFiles(paths []string) (map[string]string, error) {
	result := make(map[string]string, len(paths))
	for _, path := range paths {
		b, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", path, err)
		}
		result[path] = string(b)
	}
	return result, nil
}

func StageFiles(paths []string) error {
	if len(paths) == 0 {
		return nil
	}
	args := append([]string{"add", "--"}, paths...)
	_, err := runGit(args...)
	return err
}

func StatusPorcelain() (string, error) {
	return runGit("status", "--porcelain")
}

func IsWorkingTreeClean() (bool, error) {
	out, err := StatusPorcelain()
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(out) == "", nil
}

func CurrentBranch() (string, error) {
	out, err := runGit("rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out), nil
}

func ListRemotes() ([]string, error) {
	out, err := runGit("remote")
	if err != nil {
		return nil, err
	}
	return splitNonEmptyLines(out), nil
}

func RevisionExists(rev string) (bool, error) {
	rev = strings.TrimSpace(rev)
	if rev == "" {
		return false, nil
	}

	cmd := exec.Command("git", "rev-parse", "--verify", "--quiet", rev)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() == 1 {
			return false, nil
		}
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return false, fmt.Errorf("git rev-parse --verify %s failed: %s", rev, msg)
	}
	return true, nil
}

func ResolveRevision(rev string) (string, error) {
	if strings.TrimSpace(rev) == "" {
		rev = "HEAD"
	}
	out, err := runGit("rev-parse", rev)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out), nil
}

func CheckoutBranch(branch, startPoint string, forceReset bool) error {
	branch = strings.TrimSpace(branch)
	if branch == "" {
		return fmt.Errorf("branch is empty")
	}
	var args []string
	if forceReset {
		args = []string{"checkout", "-B", branch}
	} else {
		args = []string{"checkout", "-b", branch}
	}
	if strings.TrimSpace(startPoint) != "" {
		args = append(args, startPoint)
	}
	_, err := runGit(args...)
	return err
}

func CheckoutExistingBranch(branch string) error {
	branch = strings.TrimSpace(branch)
	if branch == "" {
		return fmt.Errorf("branch is empty")
	}
	_, err := runGit("checkout", branch)
	return err
}

func CheckoutFilesFrom(rev string, files []string) error {
	rev = strings.TrimSpace(rev)
	if rev == "" {
		rev = "HEAD"
	}
	if len(files) == 0 {
		return nil
	}
	args := []string{"checkout", rev, "--"}
	args = append(args, files...)
	_, err := runGit(args...)
	return err
}

func HardReset(rev string) error {
	rev = strings.TrimSpace(rev)
	if rev == "" {
		rev = "HEAD"
	}
	_, err := runGit("reset", "--hard", rev)
	return err
}

func RebaseStart(onto string) error {
	if strings.TrimSpace(onto) == "" {
		return fmt.Errorf("rebase target is empty")
	}
	_, err := runGit("rebase", onto)
	return err
}

func RebaseContinue() error {
	_, err := runGitWithEnv([]string{
		"GIT_EDITOR=true",
		"EDITOR=true",
		"VISUAL=true",
	}, "rebase", "--continue")
	return err
}

func RebaseAbort() error {
	_, err := runGit("rebase", "--abort")
	return err
}

func RebaseInProgress() (bool, error) {
	mergePath, err := runGit("rev-parse", "--git-path", "rebase-merge")
	if err != nil {
		return false, err
	}
	applyPath, err := runGit("rev-parse", "--git-path", "rebase-apply")
	if err != nil {
		return false, err
	}
	return pathExists(strings.TrimSpace(mergePath)) || pathExists(strings.TrimSpace(applyPath)), nil
}

func pathExists(path string) bool {
	path = strings.TrimSpace(path)
	if path == "" {
		return false
	}
	if !filepath.IsAbs(path) {
		cwd, err := os.Getwd()
		if err == nil {
			path = filepath.Join(cwd, path)
		}
	}
	_, err := os.Stat(path)
	return err == nil
}

func ApplyPatchCheck(patch string) error {
	variants := [][]string{
		{"apply", "--check", "--recount", "-"},
		{"apply", "--check", "-"},
	}
	var lastErr error
	for _, args := range variants {
		if err := runGitApply(args, patch); err == nil {
			return nil
		} else {
			lastErr = err
		}
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("patch check failed")
	}
	return lastErr
}

func ApplyPatch3Way(patch string) error {
	variants := [][]string{
		{"apply", "--3way", "--recount", "-"},
		{"apply", "--3way", "-"},
		{"apply", "--recount", "-"},
		{"apply", "-"},
	}
	var lastErr error
	for _, args := range variants {
		if err := runGitApply(args, patch); err == nil {
			return nil
		} else {
			lastErr = err
		}
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("patch apply failed")
	}
	return lastErr
}

func runGitApply(args []string, patch string) error {
	cmd := exec.Command("git", args...)
	cmd.Stdin = strings.NewReader(patch)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return fmt.Errorf("patch apply failed: %s", msg)
	}
	return nil
}

func RecentCommits(limit int) (string, error) {
	if limit <= 0 {
		limit = 10
	}
	return runGit("log", fmt.Sprintf("-%d", limit), "--oneline")
}

func CommitHistory(limit int, revRange string) (string, error) {
	if limit <= 0 {
		limit = 30
	}
	args := []string{
		"log",
		fmt.Sprintf("-%d", limit),
		"--date=short",
		"--pretty=format:%h %ad %an %s",
	}
	if strings.TrimSpace(revRange) != "" {
		args = append(args, revRange)
	}
	return runGit(args...)
}

func Commit(message string) error {
	message = strings.TrimSpace(message)
	if message == "" {
		return fmt.Errorf("empty commit message")
	}
	cmd := exec.Command("git", "commit", "-m", message)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func CommitMessage(message string) error {
	message = strings.TrimSpace(message)
	if message == "" {
		return fmt.Errorf("empty commit message")
	}
	cmd := exec.Command("git", "commit", "-F", "-")
	cmd.Stdin = strings.NewReader(message + "\n")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func ShowCommit(rev string) (string, error) {
	return runGit("show", "--patch", "--stat", rev)
}

func ReadFile(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func FileHistory(path string, limit int) (string, error) {
	if limit <= 0 {
		limit = 20
	}
	return runGit("log", fmt.Sprintf("-%d", limit), "--oneline", "--", path)
}

func PickaxeHistory(symbol string, limit int) (string, error) {
	if limit <= 0 {
		limit = 20
	}
	return runGit("log", fmt.Sprintf("-%d", limit), "--oneline", "-S", symbol)
}

func GrepSymbol(symbol string) (string, error) {
	cmd := exec.Command("git", "grep", "-n", symbol)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() == 1 {
			return "", nil // no matches
		}
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return "", fmt.Errorf("git grep failed: %s", msg)
	}
	return stdout.String(), nil
}

func GrepWordSymbol(symbol string) (string, error) {
	symbol = strings.TrimSpace(symbol)
	if symbol == "" {
		return "", nil
	}
	cmd := exec.Command("git", "grep", "-n", "-w", symbol)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() == 1 {
			return "", nil // no matches
		}
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return "", fmt.Errorf("git grep failed: %s", msg)
	}
	return stdout.String(), nil
}

func TrackedFiles() ([]string, error) {
	out, err := runGit("ls-files")
	if err != nil {
		return nil, err
	}
	return splitNonEmptyLines(out), nil
}

func splitNonEmptyLines(out string) []string {
	lines := strings.Split(strings.TrimSpace(out), "\n")
	files := make([]string, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			files = append(files, line)
		}
	}
	return files
}
