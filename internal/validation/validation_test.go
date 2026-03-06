package validation

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestRunCaptureSuccess(t *testing.T) {
	out, err := RunCapture("go version")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(strings.ToLower(out), "go version") {
		t.Fatalf("expected output to contain go version, got %q", out)
	}
}

func TestRunCaptureFailure(t *testing.T) {
	_, err := RunCapture("go test ./__definitely_missing__")
	if err == nil {
		t.Fatalf("expected error")
	}
}

func TestRunCaptureRejectsShellOperatorsWhenShellDisabled(t *testing.T) {
	_, err := RunCapture("echo bad && exit 1")
	if err == nil {
		t.Fatalf("expected shell operator rejection")
	}
	if !errors.Is(err, ErrShellExecutionRequired) {
		t.Fatalf("expected ErrShellExecutionRequired, got %v", err)
	}
}

func TestRunCaptureAllowsShellWhenEnabled(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell-enabled path uses sh -lc")
	}
	out, err := RunCaptureWithOptions("echo ok && echo done", true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(out, "done") {
		t.Fatalf("expected shell output, got %q", out)
	}
}

func TestRunCaptureWithOptionsEmptyAndInvalidCases(t *testing.T) {
	out, err := RunCaptureWithOptions("", false)
	if err != nil {
		t.Fatalf("expected nil error for empty command, got %v", err)
	}
	if out != "" {
		t.Fatalf("expected empty output for empty command, got %q", out)
	}

	_, err = RunCaptureWithOptions(`go "unterminated`, false)
	if err == nil || !strings.Contains(err.Error(), "invalid test command") {
		t.Fatalf("expected parse validation error, got %v", err)
	}

	_, err = RunCaptureWithOptions("definitely_missing_xgit_binary_123", false)
	if err == nil || !errors.Is(err, ErrInvalidCommand) {
		t.Fatalf("expected ErrInvalidCommand, got %v", err)
	}
}

func TestRunPrintsOutput(t *testing.T) {
	out := captureStdout(t, func() {
		if err := Run("go version"); err != nil {
			t.Fatalf("Run failed: %v", err)
		}
	})
	if !strings.Contains(strings.ToLower(out), "go version") {
		t.Fatalf("expected Run output, got %q", out)
	}
}

func TestDetectTestCommandByManifests(t *testing.T) {
	t.Run("go.mod preferred", func(t *testing.T) {
		withTempCWD(t)
		writeTestFile(t, "go.mod", "module demo\n\ngo 1.22\n")
		if got := DetectTestCommand(); got != "go test ./..." {
			t.Fatalf("expected go test command, got %q", got)
		}
	})

	t.Run("package.json with pnpm", func(t *testing.T) {
		withTempCWD(t)
		writeTestFile(t, "package.json", `{"name":"demo"}`)
		pathDir := t.TempDir()
		createFakeCommand(t, pathDir, "pnpm")
		t.Setenv("PATH", pathDir)
		if got := DetectTestCommand(); got != "pnpm test" {
			t.Fatalf("expected pnpm test, got %q", got)
		}
	})

	t.Run("package.json with npm fallback", func(t *testing.T) {
		withTempCWD(t)
		writeTestFile(t, "package.json", `{"name":"demo"}`)
		pathDir := t.TempDir()
		createFakeCommand(t, pathDir, "npm")
		t.Setenv("PATH", pathDir)
		if got := DetectTestCommand(); got != "npm test" {
			t.Fatalf("expected npm test, got %q", got)
		}
	})

	t.Run("python manifests", func(t *testing.T) {
		withTempCWD(t)
		writeTestFile(t, "pyproject.toml", "[project]\nname='demo'\n")
		if got := DetectTestCommand(); got != "pytest" {
			t.Fatalf("expected pytest for pyproject, got %q", got)
		}
	})

	t.Run("requirements fallback", func(t *testing.T) {
		withTempCWD(t)
		writeTestFile(t, "requirements.txt", "pytest\n")
		if got := DetectTestCommand(); got != "pytest" {
			t.Fatalf("expected pytest for requirements, got %q", got)
		}
	})

	t.Run("makefile fallback", func(t *testing.T) {
		withTempCWD(t)
		writeTestFile(t, "Makefile", "test:\n\t@echo ok\n")
		if got := DetectTestCommand(); got != "make test" {
			t.Fatalf("expected make test, got %q", got)
		}
	})

	t.Run("no manifest", func(t *testing.T) {
		withTempCWD(t)
		t.Setenv("PATH", t.TempDir())
		if got := DetectTestCommand(); got != "" {
			t.Fatalf("expected empty detection without manifests, got %q", got)
		}
	})
}

func withTempCWD(t *testing.T) {
	t.Helper()
	oldwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	tmp := t.TempDir()
	if err := os.Chdir(tmp); err != nil {
		t.Fatalf("chdir: %v", err)
	}
	t.Cleanup(func() { _ = os.Chdir(oldwd) })
}

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write file %s: %v", path, err)
	}
}

func createFakeCommand(t *testing.T, dir, name string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		path := filepath.Join(dir, name+".cmd")
		content := "@echo off\r\nexit /b 0\r\n"
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatalf("write fake command: %v", err)
		}
		return
	}
	path := filepath.Join(dir, name)
	content := "#!/usr/bin/env sh\nexit 0\n"
	if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
		t.Fatalf("write fake command: %v", err)
	}
}

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("stdout pipe: %v", err)
	}
	os.Stdout = w
	defer func() { os.Stdout = old }()

	done := make(chan string, 1)
	go func() {
		var buf bytes.Buffer
		_, _ = io.Copy(&buf, r)
		done <- buf.String()
	}()

	fn()
	_ = w.Close()
	out := <-done
	_ = r.Close()
	return out
}
