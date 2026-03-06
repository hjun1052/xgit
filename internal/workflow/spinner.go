package workflow

import (
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/hjun1052/xgit/internal/ui"
)

var spinnerFrames = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

// spinnerTickInterval controls frame refresh speed.
// It is configurable in tests for deterministic coverage.
var spinnerTickInterval = 90 * time.Millisecond

// terminalCheck is injected in tests to simulate TTY/non-TTY environments.
var terminalCheck = isTerminal

func startSpinner(label string) func() {
	if spinnerDisabled() {
		return func() {}
	}

	label = strings.TrimSpace(label)
	if label == "" {
		label = "Working..."
	}

	done := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(1)

	go func() {
		defer wg.Done()
		ticker := time.NewTicker(spinnerTickInterval)
		defer ticker.Stop()

		idx := 0
		for {
			select {
			case <-done:
				return
			case <-ticker.C:
				frame := spinnerFrames[idx%len(spinnerFrames)]
				idx++
				fmt.Fprintf(os.Stderr, "\r%s %s", ui.AccentErr(frame), label)
			}
		}
	}()

	var once sync.Once
	return func() {
		once.Do(func() {
			close(done)
			wg.Wait()
			fmt.Fprint(os.Stderr, "\r\033[K")
		})
	}
}

func progressf(format string, args ...any) {
	msg := strings.TrimSpace(fmt.Sprintf(format, args...))
	if msg == "" {
		return
	}
	fmt.Fprintf(os.Stderr, "%s %s\n", ui.InfoErr("[xgit]"), msg)
}

func spinnerDisabled() bool {
	if !terminalCheck(os.Stderr) {
		return true
	}
	v := strings.ToLower(strings.TrimSpace(os.Getenv("XGIT_NO_SPINNER")))
	return v == "1" || v == "true" || v == "yes" || v == "on"
}

func isTerminal(f *os.File) bool {
	if f == nil {
		return false
	}
	fi, err := f.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeCharDevice != 0
}
