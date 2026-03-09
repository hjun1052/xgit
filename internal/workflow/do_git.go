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

type DoGitOptions struct {
	Goal    string
	Runtime RuntimeOptions
}

func RunDoGit(ctx context.Context, cfg *cfgpkg.Config, opts DoGitOptions) error {
	goal := strings.TrimSpace(opts.Goal)
	if goal == "" {
		return fmt.Errorf("goal is empty")
	}

	provider, err := loadProvider(ctx, cfg, opts.Runtime)
	if err != nil {
		return err
	}
	system, user := prompt.DoGitPrompt(goal, currentRepositoryContext())
	resp, err := generateWithRetry(ctx, provider, model.Request{
		Task:         "do-git",
		SystemPrompt: system,
		UserPrompt:   user,
	})
	if err != nil {
		return err
	}

	fmt.Println(strings.TrimSpace(resp.Text))
	return nil
}

func currentRepositoryContext() string {
	if err := gitutil.EnsureRepository(); err != nil {
		return "Repository context:\n- Not currently inside a git repository."
	}

	branch, err := gitutil.CurrentBranch()
	if err != nil || strings.TrimSpace(branch) == "" {
		branch = "(unknown)"
	}

	status, err := gitutil.StatusPorcelain()
	if err != nil || strings.TrimSpace(status) == "" {
		status = "(clean working tree)"
	}

	recent, err := gitutil.RecentCommits(5)
	if err != nil || strings.TrimSpace(recent) == "" {
		recent = "(no recent commits found)"
	}

	remotes, err := gitutil.ListRemotes()
	if err != nil {
		remotes = nil
	}

	return fmt.Sprintf(`Repository context:
- Current branch: %s
- Remotes: %s
- Preferred comparison base: %s
- Working tree:
%s
- Recent commits:
%s`, branch, formatRemotes(remotes), preferredComparisonBase(), status, recent)
}

func formatRemotes(remotes []string) string {
	if len(remotes) == 0 {
		return "(none)"
	}
	return strings.Join(remotes, ", ")
}

func preferredComparisonBase() string {
	for _, candidate := range []string{
		"origin/main",
		"origin/master",
		"upstream/main",
		"upstream/master",
		"main",
		"master",
	} {
		ok, err := gitutil.RevisionExists(candidate)
		if err == nil && ok {
			return candidate
		}
	}
	return "(none detected; inspect branches with git branch --all)"
}
