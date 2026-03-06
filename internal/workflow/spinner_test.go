package workflow

import (
	"os"
	"strings"
	"testing"
	"time"
)

func TestSpinnerDisabledModes(t *testing.T) {
	origCheck := terminalCheck
	t.Cleanup(func() { terminalCheck = origCheck })

	terminalCheck = func(*os.File) bool { return true }
	t.Setenv("XGIT_NO_SPINNER", "")
	if spinnerDisabled() {
		t.Fatalf("expected spinner enabled when terminal is available and env flag is empty")
	}

	for _, value := range []string{"1", "true", "yes", "on"} {
		t.Setenv("XGIT_NO_SPINNER", value)
		if !spinnerDisabled() {
			t.Fatalf("expected spinner disabled for XGIT_NO_SPINNER=%q", value)
		}
	}

	terminalCheck = func(*os.File) bool { return false }
	t.Setenv("XGIT_NO_SPINNER", "")
	if !spinnerDisabled() {
		t.Fatalf("expected spinner disabled when stderr is not a terminal")
	}
}

func TestStartSpinnerAndProgressOutput(t *testing.T) {
	origCheck := terminalCheck
	origTick := spinnerTickInterval
	t.Cleanup(func() {
		terminalCheck = origCheck
		spinnerTickInterval = origTick
	})
	terminalCheck = func(*os.File) bool { return true }
	spinnerTickInterval = 5 * time.Millisecond
	t.Setenv("XGIT_NO_SPINNER", "")

	out := captureStderr(t, func() {
		stop := startSpinner("Testing spinner")
		time.Sleep(30 * time.Millisecond)
		stop()
		stop() // idempotent stop must be safe.
		progressf("step %d", 2)
		progressf("  ")
	})

	if !strings.Contains(out, "Testing spinner") {
		t.Fatalf("expected spinner label in output, got %q", out)
	}
	if !strings.Contains(out, "\033[K") {
		t.Fatalf("expected spinner clear sequence in output, got %q", out)
	}
	if !strings.Contains(out, "[xgit] step 2") {
		t.Fatalf("expected progress line in output, got %q", out)
	}
}
