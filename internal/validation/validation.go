package validation

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"

	"github.com/hjun1052/xgit/internal/cmdparse"
)

var (
	ErrShellExecutionRequired = errors.New("shell execution required")
	ErrInvalidCommand         = errors.New("invalid command")
)

func DetectTestCommand() string {
	if _, err := os.Stat("go.mod"); err == nil {
		return "go test ./..."
	}
	if _, err := os.Stat("package.json"); err == nil {
		if _, err := exec.LookPath("pnpm"); err == nil {
			return "pnpm test"
		}
		if _, err := exec.LookPath("npm"); err == nil {
			return "npm test"
		}
	}
	if _, err := os.Stat("pyproject.toml"); err == nil {
		return "pytest"
	}
	if _, err := os.Stat("requirements.txt"); err == nil {
		return "pytest"
	}
	if _, err := os.Stat("Makefile"); err == nil {
		return "make test"
	}
	return ""
}

func Run(testCmd string) error {
	out, err := RunCapture(testCmd)
	if out != "" {
		fmt.Print(out)
	}
	return err
}

func RunCapture(testCmd string) (string, error) {
	return RunCaptureWithOptions(testCmd, false)
}

func RunCaptureWithOptions(testCmd string, allowShell bool) (string, error) {
	if testCmd == "" {
		return "", nil
	}

	var cmd *exec.Cmd
	if allowShell {
		cmd = exec.Command("sh", "-lc", testCmd)
	} else {
		args, err := cmdparse.ParseWords(testCmd)
		if err != nil {
			return "", fmt.Errorf("invalid test command: %w", err)
		}
		if len(args) == 0 {
			return "", nil
		}
		if cmdparse.HasShellOperators(args) {
			return "", fmt.Errorf("%w: test command uses shell operators; enable shell mode with `xgit config set allow-shell on`", ErrShellExecutionRequired)
		}
		cmd = exec.Command(args[0], args[1:]...)
	}

	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	if err := cmd.Run(); err != nil {
		if out.Len() == 0 {
			var execErr *exec.Error
			if errors.As(err, &execErr) {
				return "", fmt.Errorf("%w: %s (%v)", ErrInvalidCommand, testCmd, err)
			}
		}
		return out.String(), fmt.Errorf("validation failed (%s): %w", testCmd, err)
	}
	return out.String(), nil
}
