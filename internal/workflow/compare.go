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

type CompareOptions struct {
	Left    string
	Right   string
	Paths   []string
	Format  string
	Runtime RuntimeOptions
}

func RunCompare(ctx context.Context, cfg *cfgpkg.Config, opts CompareOptions) error {
	if err := gitutil.EnsureRepository(); err != nil {
		return err
	}
	if opts.Format != "md" && opts.Format != "json" {
		return fmt.Errorf("format must be md or json")
	}

	diff, err := gitutil.CompareDiff(opts.Left, opts.Right, opts.Paths)
	if err != nil {
		return err
	}
	if strings.TrimSpace(diff) == "" {
		return fmt.Errorf("no diff for comparison scope %s", compareScopeLabel(opts.Left, opts.Right, opts.Paths))
	}

	diffForPrompt, truncated := truncateForPrompt(diff, maxReviewDiffChars)
	if truncated {
		warnPromptTruncation("compare diff", len(diff), maxReviewDiffChars)
	}

	provider, err := loadProvider(ctx, cfg, opts.Runtime)
	if err != nil {
		return err
	}
	system, user := prompt.ComparePrompt(compareScopeLabel(opts.Left, opts.Right, opts.Paths), diffForPrompt, opts.Format)
	resp, err := generateWithRetry(ctx, provider, model.Request{
		Task:         "compare",
		SystemPrompt: system,
		UserPrompt:   user,
	})
	if err != nil {
		return err
	}

	fmt.Println(strings.TrimSpace(resp.Text))
	return nil
}

func compareScopeLabel(left, right string, paths []string) string {
	scope := strings.TrimSpace(left)
	if strings.TrimSpace(right) != "" {
		scope = fmt.Sprintf("%s vs %s", strings.TrimSpace(left), strings.TrimSpace(right))
	} else if scope != "" && !strings.Contains(scope, "..") {
		scope = fmt.Sprintf("%s vs HEAD", scope)
	}
	if len(paths) > 0 {
		scope += fmt.Sprintf(" (paths: %s)", strings.Join(paths, ", "))
	}
	return scope
}
