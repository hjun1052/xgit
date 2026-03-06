package workflow

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	cfgpkg "github.com/hjun1052/xgit/internal/config"
)

func TestRunDeadcodeAdditionalGuards(t *testing.T) {
	t.Setenv("XGIT_NO_SPINNER", "1")

	t.Run("language cannot be detected", func(t *testing.T) {
		repo := t.TempDir()
		runCmdDeadcode(t, repo, "git", "init")
		runCmdDeadcode(t, repo, "git", "config", "user.email", "test@example.com")
		runCmdDeadcode(t, repo, "git", "config", "user.name", "Test")
		writeFileForTest(t, filepath.Join(repo, "README.md"), "# docs only\n")
		runCmdDeadcode(t, repo, "git", "add", ".")
		runCmdDeadcode(t, repo, "git", "commit", "-m", "docs")
		enterRepo(t, repo)

		err := RunDeadcode(context.Background(), cfgpkg.Default(), DeadcodeOptions{})
		if err == nil || !strings.Contains(err.Error(), "could not detect language") {
			t.Fatalf("expected language detection error, got %v", err)
		}
	})

	t.Run("no symbol definitions found", func(t *testing.T) {
		repo := t.TempDir()
		runCmdDeadcode(t, repo, "git", "init")
		runCmdDeadcode(t, repo, "git", "config", "user.email", "test@example.com")
		runCmdDeadcode(t, repo, "git", "config", "user.name", "Test")
		writeFileForTest(t, filepath.Join(repo, "main.go"), "package main\n\n// no funcs\n")
		runCmdDeadcode(t, repo, "git", "add", ".")
		runCmdDeadcode(t, repo, "git", "commit", "-m", "main")
		enterRepo(t, repo)

		out := captureStdout(t, func() {
			if err := RunDeadcode(context.Background(), cfgpkg.Default(), DeadcodeOptions{Lang: "go"}); err != nil {
				t.Fatalf("RunDeadcode(no defs): %v", err)
			}
		})
		if !strings.Contains(out, "No symbol definitions found") {
			t.Fatalf("expected no-definitions warning, got %q", out)
		}
	})

	t.Run("no obvious candidates", func(t *testing.T) {
		repo := t.TempDir()
		runCmdDeadcode(t, repo, "git", "init")
		runCmdDeadcode(t, repo, "git", "config", "user.email", "test@example.com")
		runCmdDeadcode(t, repo, "git", "config", "user.name", "Test")
		writeFileForTest(t, filepath.Join(repo, "calc.go"), `package calc

func helper() int { return 1 }
func useHelper() int { return helper() }
func useHelperAgain() int { return useHelper() + helper() }
func entry() int { return useHelperAgain() }
func CallEntry() int { return entry() }
`)
		runCmdDeadcode(t, repo, "git", "add", ".")
		runCmdDeadcode(t, repo, "git", "commit", "-m", "calc")
		enterRepo(t, repo)

		out := captureStdout(t, func() {
			if err := RunDeadcode(context.Background(), cfgpkg.Default(), DeadcodeOptions{
				Lang:            "go",
				IncludeExported: false,
			}); err != nil {
				t.Fatalf("RunDeadcode(no candidates): %v", err)
			}
		})
		if !strings.Contains(out, "No obvious dead-code candidates found.") {
			t.Fatalf("expected no-candidates output, got %q", out)
		}
	})
}

func TestRunDeadcodeNoTrackedFilesMessage(t *testing.T) {
	repo := t.TempDir()
	runCmdDeadcode(t, repo, "git", "init")
	runCmdDeadcode(t, repo, "git", "config", "user.email", "test@example.com")
	runCmdDeadcode(t, repo, "git", "config", "user.name", "Test")
	enterRepo(t, repo)

	out := captureStdout(t, func() {
		if err := RunDeadcode(context.Background(), cfgpkg.Default(), DeadcodeOptions{}); err != nil {
			t.Fatalf("RunDeadcode(no tracked files): %v", err)
		}
	})
	if !strings.Contains(out, "No tracked files.") {
		t.Fatalf("expected no tracked files output, got %q", out)
	}
}

func TestCollectSymbolDefinitionsReadFileError(t *testing.T) {
	tmp := t.TempDir()
	missing := filepath.Join(tmp, "missing.go")
	_ = os.Remove(missing)

	_, err := collectSymbolDefinitions([]string{missing}, "go")
	if err == nil {
		t.Fatalf("expected read file error for missing path")
	}
}
