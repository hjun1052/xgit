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

type CommitOptions struct {
	Apply             bool
	Range             string
	InteractivePrompt bool
	Runtime           RuntimeOptions
}

func RunCommit(ctx context.Context, cfg *cfgpkg.Config, opts CommitOptions) error {
	if err := gitutil.EnsureRepository(); err != nil {
		return err
	}

	var (
		diff string
		err  error
	)
	if strings.TrimSpace(opts.Range) == "" {
		diff, err = gitutil.StagedDiff()
	} else {
		diff, err = gitutil.RangeDiff(opts.Range)
	}
	if err != nil {
		return err
	}
	if strings.TrimSpace(diff) == "" {
		return fmt.Errorf("no diff to analyze")
	}
	if opts.Apply && strings.TrimSpace(opts.Range) != "" {
		return fmt.Errorf("--apply cannot be used with --range (apply uses staged changes)")
	}

	diffForPrompt, truncated := truncateForPrompt(diff, maxCommitDiffChars)
	if truncated {
		warnPromptTruncation("commit diff", len(diff), maxCommitDiffChars)
	}

	provider, err := loadProvider(ctx, cfg, opts.Runtime)
	if err != nil {
		return err
	}
	system, user := prompt.CommitPrompt(diffForPrompt)
	resp, err := generateWithRetry(ctx, provider, model.Request{
		Task:         "commit-message",
		SystemPrompt: system,
		UserPrompt:   user,
	})
	if err != nil {
		return err
	}

	message := strings.TrimSpace(resp.Text)
	fmt.Println(message)
	if strings.TrimSpace(message) == "" {
		return fmt.Errorf("generated message is empty")
	}

	if opts.Apply {
		return gitutil.CommitMessage(message)
	}
	if strings.TrimSpace(opts.Range) != "" {
		return nil
	}
	if !opts.InteractivePrompt {
		return nil
	}

	interactive, err := isInteractiveInput()
	if err != nil {
		return err
	}
	if !interactive {
		return nil
	}

	current := message
	for {
		rawChoice, err := requestInputLine("Commit with this message? [y]es / [m]odify / [n]o: ")
		if err != nil {
			return err
		}
		if strings.TrimSpace(rawChoice) == "" {
			rawChoice = "n"
		}

		choice, ok := normalizeCommitChoice(rawChoice)
		if !ok {
			fmt.Println(ui.Warning("Please enter y, m, or n."))
			continue
		}

		switch choice {
		case "y":
			return gitutil.CommitMessage(current)
		case "n":
			fmt.Println(ui.Warning("Commit skipped."))
			return nil
		case "m":
			instruction, err := requestInputLine("How should I rewrite it? ")
			if err != nil {
				return err
			}
			if strings.TrimSpace(instruction) == "" {
				fmt.Println(ui.Warning("Rewrite instruction is empty. Keeping previous message."))
				continue
			}

			system, user := prompt.CommitRewritePrompt(diffForPrompt, current, instruction)
			rewritten, err := generateWithRetry(ctx, provider, model.Request{
				Task:         "commit-message",
				SystemPrompt: system,
				UserPrompt:   user,
			})
			if err != nil {
				return err
			}
			current = strings.TrimSpace(rewritten.Text)
			if current == "" {
				return fmt.Errorf("rewritten commit message is empty")
			}
			fmt.Println()
			fmt.Println(ui.Accent("Rewritten commit message:"))
			fmt.Println(current)
		}
	}
}

func firstLine(s string) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	if len(lines) == 0 {
		return ""
	}
	return strings.TrimSpace(lines[0])
}

func normalizeCommitChoice(input string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(input)) {
	case "y", "yes":
		return "y", true
	case "m", "modify", "edit", "rewrite":
		return "m", true
	case "n", "no":
		return "n", true
	default:
		return "", false
	}
}
