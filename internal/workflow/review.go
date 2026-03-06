package workflow

import (
	"context"
	"fmt"
	"strings"

	cfgpkg "github.com/hjun1052/xgit/internal/config"
	"github.com/hjun1052/xgit/internal/gitutil"
	"github.com/hjun1052/xgit/internal/model"
	"github.com/hjun1052/xgit/internal/prompt"
)

type ReviewOptions struct {
	Base    string
	Format  string
	Runtime RuntimeOptions
}

func RunReview(ctx context.Context, cfg *cfgpkg.Config, opts ReviewOptions) error {
	if err := gitutil.EnsureRepository(); err != nil {
		return err
	}
	diff, err := gitutil.BaseDiff(opts.Base)
	if err != nil {
		return err
	}
	if strings.TrimSpace(diff) == "" {
		return fmt.Errorf("no diff between %s and HEAD", opts.Base)
	}

	if opts.Format != "md" && opts.Format != "json" {
		return fmt.Errorf("format must be md or json")
	}

	diffForPrompt, truncated := truncateForPrompt(diff, maxReviewDiffChars)
	if truncated {
		warnPromptTruncation("review diff", len(diff), maxReviewDiffChars)
	}

	provider, err := loadProvider(ctx, cfg, opts.Runtime)
	if err != nil {
		return err
	}
	system, user := prompt.ReviewPrompt(diffForPrompt, opts.Format)
	resp, err := generateWithRetry(ctx, provider, model.Request{
		Task:         "review",
		SystemPrompt: system,
		UserPrompt:   user,
	})
	if err != nil {
		return err
	}

	fmt.Println(strings.TrimSpace(resp.Text))
	return nil
}
