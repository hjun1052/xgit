package workflow

import (
	"errors"
	"os"
	"strings"
	"testing"
)

func TestRequestApplyApprovalInteractiveChoices(t *testing.T) {
	restoreInteractive := forceInteractiveInputForTest(t, true)
	defer restoreInteractive()
	t.Setenv("XGIT_NO_SPINNER", "1")

	t.Run("yes", func(t *testing.T) {
		restoreStdin := provideStdinLines(t, "yes\n")
		defer restoreStdin()
		resetInputReaderForTest()

		ok, err := requestApplyApproval("Apply now? ")
		if err != nil {
			t.Fatalf("requestApplyApproval yes: %v", err)
		}
		if !ok {
			t.Fatalf("expected yes approval")
		}
	})

	t.Run("no", func(t *testing.T) {
		restoreStdin := provideStdinLines(t, "n\n")
		defer restoreStdin()
		resetInputReaderForTest()

		ok, err := requestApplyApproval("Apply now? ")
		if err != nil {
			t.Fatalf("requestApplyApproval no: %v", err)
		}
		if ok {
			t.Fatalf("expected no approval")
		}
	})
}

func TestRequestApplyApprovalInteractiveError(t *testing.T) {
	prev := interactiveInputCheck
	interactiveInputCheck = func() (bool, error) {
		return false, errors.New("stdin failed")
	}
	t.Cleanup(func() { interactiveInputCheck = prev })

	ok, err := requestApplyApproval("Apply? ")
	if err == nil || !strings.Contains(err.Error(), "stdin failed") {
		t.Fatalf("expected interactive error, got ok=%v err=%v", ok, err)
	}
}

func TestRequestInputLineEOFWithoutNewline(t *testing.T) {
	restoreStdin := provideStdinLines(t, "partial-input")
	defer restoreStdin()
	resetInputReaderForTest()

	line, err := requestInputLine("Prompt: ")
	if err != nil {
		t.Fatalf("requestInputLine EOF: %v", err)
	}
	if line != "partial-input" {
		t.Fatalf("expected partial EOF line, got %q", line)
	}
}

func TestDetectInteractiveInputError(t *testing.T) {
	prev := os.Stdin
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	_ = w.Close()
	_ = r.Close()
	os.Stdin = r
	t.Cleanup(func() { os.Stdin = prev })

	_, err = detectInteractiveInput()
	if err == nil {
		t.Fatalf("expected detectInteractiveInput to fail for closed stdin")
	}
}

func resetInputReaderForTest() {
	inputReaderMu.Lock()
	defer inputReaderMu.Unlock()
	cachedInputReader = nil
	cachedInputSource = nil
}
