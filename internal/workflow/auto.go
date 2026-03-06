package workflow

import (
	"context"
	"errors"
	"fmt"
	"strings"

	cfgpkg "github.com/hjun1052/xgit/internal/config"
	"github.com/hjun1052/xgit/internal/gitutil"
	"github.com/hjun1052/xgit/internal/ui"
	"github.com/hjun1052/xgit/internal/validation"
)

type AutoOptions struct {
	Base       string
	TestCmd    string
	Aggressive bool
	Runtime    RuntimeOptions
}

func RunAuto(ctx context.Context, cfg *cfgpkg.Config, opts AutoOptions) error {
	if err := gitutil.EnsureRepository(); err != nil {
		return err
	}

	conflicts, err := gitutil.ConflictedFiles()
	if err != nil {
		return err
	}
	if len(conflicts) > 0 {
		fmt.Printf("%s\n", ui.Warning(fmt.Sprintf("Auto detected %d merge conflict(s). Running xgit merge.", len(conflicts))))
		return RunMerge(ctx, cfg, MergeOptions{
			AutoApply: opts.Aggressive,
			Format:    "md",
			Runtime:   opts.Runtime,
		})
	}

	testCmd := strings.TrimSpace(opts.TestCmd)
	if testCmd == "" {
		testCmd = strings.TrimSpace(cfg.TestCommand)
	}
	if testCmd == "" {
		testCmd = validation.DetectTestCommand()
	}
	if testCmd != "" {
		stopSpinner := startSpinner(fmt.Sprintf("Auto pre-check tests (%s)", testCmd))
		_, testErr := validation.RunCaptureWithOptions(testCmd, cfg.AllowShellCommands)
		stopSpinner()
		if testErr != nil {
			if errors.Is(testErr, validation.ErrShellExecutionRequired) || errors.Is(testErr, validation.ErrInvalidCommand) {
				return testErr
			}
			fmt.Println(ui.Warning("Auto detected failing tests. Running xgit test-fix."))
			return RunTestFix(ctx, cfg, TestFixOptions{
				TestCmd:   testCmd,
				AutoApply: opts.Aggressive,
				Runtime:   opts.Runtime,
			})
		}
	}

	base := strings.TrimSpace(opts.Base)
	if base == "" {
		base = "main"
	}
	diff, err := gitutil.BaseDiff(base)
	if err == nil && strings.TrimSpace(diff) != "" {
		fmt.Printf("%s\n", ui.Accent(fmt.Sprintf("Auto running review against %s...", base)))
		if err := RunReview(ctx, cfg, ReviewOptions{
			Base:    base,
			Format:  "md",
			Runtime: opts.Runtime,
		}); err != nil {
			return err
		}
	}

	staged, err := gitutil.StagedDiff()
	if err != nil {
		return err
	}
	if strings.TrimSpace(staged) != "" {
		fmt.Println(ui.Accent("Auto generating commit message from staged changes..."))
		return RunCommit(ctx, cfg, CommitOptions{
			Apply:             false,
			InteractivePrompt: false,
			Runtime:           opts.Runtime,
		})
	}

	fmt.Println(ui.Success("Auto completed. No actionable issues detected."))
	return nil
}
