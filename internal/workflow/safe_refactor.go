package workflow

import (
	"context"
	"fmt"
	"strings"

	cfgpkg "github.com/hjun1052/xgit/internal/config"
	"github.com/hjun1052/xgit/internal/gitutil"
	"github.com/hjun1052/xgit/internal/model"
	"github.com/hjun1052/xgit/internal/prompt"
	"github.com/hjun1052/xgit/internal/ui"
)

type SafeRefactorOptions struct {
	Base       string
	Focus      string
	AutoApply  bool
	NoRollback bool
	Runtime    RuntimeOptions
}

func RunSafeRefactor(ctx context.Context, cfg *cfgpkg.Config, opts SafeRefactorOptions) error {
	if err := gitutil.EnsureRepository(); err != nil {
		return err
	}
	clean, err := gitutil.IsWorkingTreeClean()
	if err != nil {
		return err
	}
	if !clean {
		return fmt.Errorf("safe-refactor requires a clean working tree (commit/stash your changes first)")
	}

	base := strings.TrimSpace(opts.Base)
	if base == "" {
		base = "main"
	}
	focus := strings.TrimSpace(opts.Focus)
	if focus == "" {
		focus = "structure"
	}

	diff, err := gitutil.BaseDiff(base)
	if err != nil {
		return err
	}
	if strings.TrimSpace(diff) == "" {
		return fmt.Errorf("no diff between %s and HEAD to refactor", base)
	}

	diffForPrompt, truncated := truncateForPrompt(diff, maxEnhanceDiffChars)
	if truncated {
		warnPromptTruncation("safe-refactor diff", len(diff), maxEnhanceDiffChars)
	}

	provider, err := loadProvider(ctx, cfg, opts.Runtime)
	if err != nil {
		return err
	}
	system, user := prompt.SafeRefactorPrompt(diffForPrompt, focus)
	resp, err := generateWithRetry(ctx, provider, model.Request{
		Task:         "safe-refactor",
		SystemPrompt: system,
		UserPrompt:   user,
	})
	if err != nil {
		return err
	}

	patchText, repaired, err := preparePatchForApply(ctx, provider, resp.Text, nil)
	if repaired {
		fmt.Println(ui.Warning("[warning] safe-refactor patch format was repaired automatically."))
	}
	if err != nil {
		return err
	}
	if strings.TrimSpace(patchText) == "" {
		return fmt.Errorf("safe-refactor did not return a unified diff patch")
	}

	if !opts.AutoApply && cfg.ApprovalMode != "auto" {
		fmt.Println(ui.Accent("Generated safe-refactor patch:"))
		fmt.Println()
		fmt.Println(patchText)
		ok, err := requestApplyApproval("Apply this patch now? [y/N]: ")
		if err != nil {
			return err
		}
		if !ok {
			fmt.Println(ui.Warning("Skipped patch apply."))
			return nil
		}
	}

	if err := gitutil.ApplyPatch3Way(patchText); err != nil {
		return err
	}
	fmt.Println(ui.Accent("Patch applied. Running validation..."))

	if err := runValidationIfEnabled(cfg); err != nil {
		if opts.NoRollback {
			return err
		}
		resetErr := gitutil.HardReset("HEAD")
		if resetErr != nil {
			return fmt.Errorf("validation failed (%v) and rollback failed (%v)", err, resetErr)
		}
		return fmt.Errorf("validation failed; changes were rolled back: %w", err)
	}

	fmt.Println(ui.Success("safe-refactor applied successfully."))
	return nil
}
