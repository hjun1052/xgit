package workflow

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	cfgpkg "github.com/hjun1052/xgit/internal/config"
)

func TestDetectDeadcodeLang(t *testing.T) {
	if got := detectDeadcodeLang([]string{"main.go", "README.md"}); got != "go" {
		t.Fatalf("expected go, got %q", got)
	}
	if got := detectDeadcodeLang([]string{"index.tsx"}); got != "ts" {
		t.Fatalf("expected ts, got %q", got)
	}
	if got := detectDeadcodeLang([]string{"mod.py"}); got != "py" {
		t.Fatalf("expected py, got %q", got)
	}
	if got := detectDeadcodeLang([]string{"notes.txt"}); got != "" {
		t.Fatalf("expected empty lang, got %q", got)
	}
}

func TestFileFilterHelpers(t *testing.T) {
	if !shouldSkipDeadcodeFile("a_test.go") {
		t.Fatalf("expected go test file to be skipped")
	}
	if shouldSkipDeadcodeFile("main.go") {
		t.Fatalf("did not expect main.go to be skipped")
	}

	cases := []struct {
		lang string
		ext  string
		ok   bool
	}{
		{"go", ".go", true},
		{"ts", ".tsx", true},
		{"js", ".jsx", true},
		{"py", ".py", true},
		{"go", ".ts", false},
	}
	for _, tc := range cases {
		if got := matchesLangExt(tc.lang, tc.ext); got != tc.ok {
			t.Fatalf("matchesLangExt(%q,%q)=%v, want %v", tc.lang, tc.ext, got, tc.ok)
		}
	}
}

func TestCollectSymbolDefinitionsGo(t *testing.T) {
	tmp := t.TempDir()
	file := filepath.Join(tmp, "calc.go")
	content := `package calc

func Add(a, b int) int { return a + b }
func init() {}
func hidden() int { return 1 }
`
	if err := os.WriteFile(file, []byte(content), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}

	defs, err := collectSymbolDefinitions([]string{file}, "go")
	if err != nil {
		t.Fatalf("collectSymbolDefinitions: %v", err)
	}
	names := make([]string, 0, len(defs))
	for _, d := range defs {
		names = append(names, d.Name)
	}
	want := []string{"Add", "hidden"}
	if !reflect.DeepEqual(names, want) {
		t.Fatalf("unexpected symbol names: got=%#v want=%#v", names, want)
	}
}

func TestRunDeadcodeFindsCandidate(t *testing.T) {
	repo := t.TempDir()
	runCmdDeadcode(t, repo, "git", "init")
	runCmdDeadcode(t, repo, "git", "config", "user.email", "test@example.com")
	runCmdDeadcode(t, repo, "git", "config", "user.name", "Test")

	mainFile := filepath.Join(repo, "calc.go")
	content := `package calc

func helper() int { return 1 }

func Used() int { return helper() }

func unusedLocal() int { return 42 }
`
	if err := os.WriteFile(mainFile, []byte(content), 0o644); err != nil {
		t.Fatalf("write calc.go: %v", err)
	}
	runCmdDeadcode(t, repo, "git", "add", "calc.go")
	runCmdDeadcode(t, repo, "git", "commit", "-m", "add go file")

	oldwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	if err := os.Chdir(repo); err != nil {
		t.Fatalf("chdir: %v", err)
	}
	t.Cleanup(func() { _ = os.Chdir(oldwd) })

	out := captureStdout(t, func() {
		err := RunDeadcode(context.Background(), cfgpkg.Default(), DeadcodeOptions{
			Lang:            "go",
			IncludeExported: true,
			Max:             20,
		})
		if err != nil {
			t.Fatalf("RunDeadcode: %v", err)
		}
	})
	if !strings.Contains(out, "Deadcode candidates") {
		t.Fatalf("expected deadcode header, got %q", out)
	}
	if !strings.Contains(out, "unusedLocal") {
		t.Fatalf("expected unusedLocal candidate, got %q", out)
	}
}

func runCmdDeadcode(t *testing.T, dir, name string, args ...string) {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%s %v failed: %v\n%s", name, args, err, string(out))
	}
}
