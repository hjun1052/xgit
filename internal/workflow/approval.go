package workflow

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"

	"github.com/hjun1052/xgit/internal/ui"
)

// interactiveInputCheck can be overridden by tests to simulate
// interactive/non-interactive stdin behavior deterministically.
var interactiveInputCheck = detectInteractiveInput

var (
	inputReaderMu     sync.Mutex
	cachedInputReader *bufio.Reader
	cachedInputSource *os.File
)

func isInteractiveInput() (bool, error) {
	return interactiveInputCheck()
}

func detectInteractiveInput() (bool, error) {
	stat, err := os.Stdin.Stat()
	if err != nil {
		return false, fmt.Errorf("stdin stat failed: %w", err)
	}
	return (stat.Mode() & os.ModeCharDevice) != 0, nil
}

func requestInputLine(prompt string) (string, error) {
	fmt.Print(ui.Info(prompt))

	inputReaderMu.Lock()
	defer inputReaderMu.Unlock()
	if cachedInputReader == nil || cachedInputSource != os.Stdin {
		cachedInputSource = os.Stdin
		cachedInputReader = bufio.NewReader(os.Stdin)
	}
	line, err := cachedInputReader.ReadString('\n')
	if err != nil {
		if err == io.EOF {
			if strings.TrimSpace(line) == "" {
				fmt.Println()
			}
			return strings.TrimSpace(line), nil
		}
		return "", err
	}
	return strings.TrimSpace(line), nil
}

func requestApplyApproval(prompt string) (bool, error) {
	interactive, err := isInteractiveInput()
	if err != nil {
		return false, err
	}
	if !interactive {
		fmt.Println(ui.Warning("Non-interactive input detected. Skipping apply (use --auto-apply to force)."))
		return false, nil
	}

	line, err := requestInputLine(prompt)
	if err != nil {
		return false, err
	}
	line = strings.ToLower(strings.TrimSpace(line))
	return line == "y" || line == "yes", nil
}
