package ui

import (
	"os"
	"testing"
)

func TestShouldColor(t *testing.T) {
	tests := []struct {
		name      string
		colorMode string
		noColor   string
		term      string
		isTTY     bool
		want      bool
	}{
		{name: "always mode", colorMode: "always", term: "xterm-256color", isTTY: false, want: true},
		{name: "never mode", colorMode: "never", term: "xterm-256color", isTTY: true, want: false},
		{name: "no color env", noColor: "1", term: "xterm-256color", isTTY: true, want: false},
		{name: "non tty auto", term: "xterm-256color", isTTY: false, want: false},
		{name: "dumb term auto", term: "dumb", isTTY: true, want: false},
		{name: "auto enabled", term: "xterm-256color", isTTY: true, want: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := shouldColor(tc.colorMode, tc.noColor, tc.term, tc.isTTY)
			if got != tc.want {
				t.Fatalf("shouldColor(...)=%v, want %v", got, tc.want)
			}
		})
	}
}

func TestColorizeAndWrappers(t *testing.T) {
	t.Run("forced color mode", func(t *testing.T) {
		t.Setenv("XGIT_COLOR", "always")
		t.Setenv("NO_COLOR", "")
		t.Setenv("TERM", "xterm-256color")

		got := colorize(nil, ansiBlue, "hello")
		if got != "hello" {
			t.Fatalf("expected nil-file colorize to return plain text, got %q", got)
		}

		colored := colorize(testRegularFile(t), ansiGreen, "ok")
		if colored == "ok" {
			t.Fatalf("expected colorized output in forced color mode")
		}

		if out := Bold("bold"); out == "bold" {
			t.Fatalf("expected Bold wrapper to colorize in forced mode")
		}
		if out := Info("info"); out == "info" {
			t.Fatalf("expected Info wrapper to colorize in forced mode")
		}
		if out := Success("success"); out == "success" {
			t.Fatalf("expected Success wrapper to colorize in forced mode")
		}
		if out := Warning("warning"); out == "warning" {
			t.Fatalf("expected Warning wrapper to colorize in forced mode")
		}
		if out := Error("error"); out == "error" {
			t.Fatalf("expected Error wrapper to colorize in forced mode")
		}
		if out := Accent("accent"); out == "accent" {
			t.Fatalf("expected Accent wrapper to colorize in forced mode")
		}
		if out := Muted("muted"); out == "muted" {
			t.Fatalf("expected Muted wrapper to colorize in forced mode")
		}
		if out := InfoErr("info"); out == "info" {
			t.Fatalf("expected InfoErr wrapper to colorize in forced mode")
		}
		if out := WarningErr("warning"); out == "warning" {
			t.Fatalf("expected WarningErr wrapper to colorize in forced mode")
		}
		if out := ErrorErr("error"); out == "error" {
			t.Fatalf("expected ErrorErr wrapper to colorize in forced mode")
		}
		if out := AccentErr("accent"); out == "accent" {
			t.Fatalf("expected AccentErr wrapper to colorize in forced mode")
		}
	})

	t.Run("disabled color mode", func(t *testing.T) {
		t.Setenv("XGIT_COLOR", "never")
		t.Setenv("NO_COLOR", "")
		t.Setenv("TERM", "xterm-256color")

		if out := Bold("plain"); out != "plain" {
			t.Fatalf("expected plain output in disabled color mode, got %q", out)
		}
		if out := colorize(testRegularFile(t), ansiRed, "x"); out != "x" {
			t.Fatalf("expected plain colorize output in disabled mode, got %q", out)
		}
	})
}

func TestSupportsColor(t *testing.T) {
	t.Setenv("XGIT_COLOR", "always")
	t.Setenv("NO_COLOR", "")
	t.Setenv("TERM", "xterm-256color")
	if supportsColor(nil) {
		t.Fatalf("expected supportsColor(nil)=false")
	}
	if !supportsColor(testRegularFile(t)) {
		t.Fatalf("expected supportsColor=true in forced color mode")
	}
}

func testRegularFile(t *testing.T) *os.File {
	t.Helper()
	f, err := os.CreateTemp(t.TempDir(), "ui-color-*.txt")
	if err != nil {
		t.Fatalf("create temp file: %v", err)
	}
	t.Cleanup(func() { _ = f.Close() })
	return f
}
