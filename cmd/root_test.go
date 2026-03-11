package cmd

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"

	cfgpkg "github.com/hjun1052/xgit/internal/config"
	"github.com/spf13/cobra"
)

func TestNewRootCommandRegistersCoreCommandsAndFlags(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	cfg := cfgpkg.Default()
	cfg.Aliases["ship"] = []string{"review --base main", "commit --apply"}
	if err := cfgpkg.Save(cfg); err != nil {
		t.Fatalf("save config: %v", err)
	}

	root := NewRootCommand()
	if root.Use != "xgit" {
		t.Fatalf("expected root use=xgit, got %q", root.Use)
	}

	required := []string{
		"config", "alias", "init", "version", "update", "commit", "auto", "enhance",
		"review", "merge", "rebase", "safe-refactor", "pr-split", "deadcode",
		"hist-debug", "compare", "do-git", "explain", "why", "map", "test-fix", "doc", "feature",
		"repo", "sync", "doctor",
	}
	for _, name := range required {
		if c, _, err := root.Find([]string{name}); err != nil || c == nil {
			t.Fatalf("expected root command to include %q", name)
		}
	}

	var aliasShortcut *cobra.Command
	for _, c := range root.Commands() {
		if c.Name() == "ship" {
			aliasShortcut = c
			break
		}
	}
	if aliasShortcut == nil {
		t.Fatalf("expected alias shortcut command to be registered")
	}
	if !aliasShortcut.Hidden {
		t.Fatalf("expected alias shortcut to be hidden")
	}

	if f := root.PersistentFlags().Lookup("provider"); f == nil {
		t.Fatalf("expected persistent provider flag")
	} else {
		if strings.Contains(f.Usage, "mock") {
			t.Fatalf("expected provider help to hide mock provider, got usage=%q", f.Usage)
		}
	}
	if f := root.PersistentFlags().Lookup("model"); f == nil {
		t.Fatalf("expected persistent model flag")
	}
	if f := newInitCommand().Flags().Lookup("provider"); f == nil {
		t.Fatalf("expected init --provider flag")
	} else {
		if strings.Contains(f.Usage, "mock") {
			t.Fatalf("expected init provider help to hide mock provider, got usage=%q", f.Usage)
		}
	}
	if !strings.Contains(root.HelpTemplate(), "Examples:") {
		t.Fatalf("expected examples in help template")
	}
}

func TestVersionCommandPrintsVersion(t *testing.T) {
	text := captureStdout(t, func() {
		cmd := newVersionCommand()
		cmd.Run(cmd, nil)
	})
	if !strings.Contains(text, "xgit ") || !strings.Contains(text, "commit=") {
		t.Fatalf("unexpected version output: %q", text)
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
