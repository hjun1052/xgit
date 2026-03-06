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

type EnhanceOptions struct {
	Base      string
	Focus     string
	AutoApply bool
	Runtime   RuntimeOptions
}

func RunEnhance(ctx context.Context, cfg *cfgpkg.Config, opts EnhanceOptions) error {
	if err := gitutil.EnsureRepository(); err != nil {
		return err
	}

	focus := strings.TrimSpace(opts.Focus)
	if focus == "" {
		focus = "all"
	}
	if focus != "all" && focus != "performance" && focus != "readability" && focus != "structure" {
		return fmt.Errorf("focus must be one of all|performance|readability|structure")
	}

	var (
		diff string
		err  error
	)
	if strings.TrimSpace(opts.Base) != "" {
		diff, err = gitutil.BaseDiff(opts.Base)
	} else {
		diff, err = gitutil.WorkingDiff()
	}
	if err != nil {
		return err
	}
	if strings.TrimSpace(diff) == "" {
		return fmt.Errorf("no diff to enhance")
	}
	diffForPrompt, truncated := truncateForPrompt(diff, maxEnhanceDiffChars)
	if truncated {
		warnPromptTruncation("enhance diff", len(diff), maxEnhanceDiffChars)
	}

	provider, err := loadProvider(ctx, cfg, opts.Runtime)
	if err != nil {
		return err
	}
	system, user := prompt.EnhancePrompt(diffForPrompt, focus)
	resp, err := generateWithRetry(ctx, provider, model.Request{
		Task:         "enhance",
		SystemPrompt: system,
		UserPrompt:   user,
	})
	if err != nil {
		return err
	}

	output := strings.TrimSpace(resp.Text)
	fmt.Println(output)

	patchText, repaired, err := preparePatchForApply(ctx, provider, output, nil)
	if repaired {
		fmt.Println()
		fmt.Println(ui.Warning("[warning] Suggested patch format was repaired automatically."))
	}
	if err != nil {
		fmt.Println()
		fmt.Println(ui.Warning(fmt.Sprintf("[warning] %v", err)))
		fmt.Println(ui.Warning("Skipping patch apply and keeping analysis output only."))
		return nil
	}
	if strings.TrimSpace(patchText) == "" {
		return nil
	}

	shouldApply := opts.AutoApply || cfg.ApprovalMode == "auto"
	if !shouldApply {
		ok, err := requestApplyApproval("\nSuggested patch is valid. Apply now? [y/N]: ")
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
	if err := runValidationIfEnabled(cfg); err != nil {
		return err
	}
	fmt.Println(ui.Success("Enhancement patch applied successfully."))
	return nil
}
