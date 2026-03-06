package workflow

import (
	"fmt"
	"strings"

	cfgpkg "github.com/hjun1052/xgit/internal/config"
	"github.com/hjun1052/xgit/internal/ui"
	"github.com/hjun1052/xgit/internal/validation"
)

func runValidationIfEnabled(cfg *cfgpkg.Config) error {
	if cfg.ValidationMode != "auto-detect" {
		return nil
	}
	testCmd := strings.TrimSpace(cfg.TestCommand)
	if testCmd == "" {
		testCmd = validation.DetectTestCommand()
	}
	if testCmd == "" {
		return nil
	}
	fmt.Printf("%s\n", ui.Accent(fmt.Sprintf("Running validation: %s", testCmd)))
	stopSpinner := startSpinner(fmt.Sprintf("Running validation (%s)", testCmd))
	out, err := validation.RunCaptureWithOptions(testCmd, cfg.AllowShellCommands)
	stopSpinner()
	if out != "" {
		fmt.Print(out)
	}
	return err
}
