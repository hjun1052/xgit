package workflow

import (
	"context"
	"fmt"
	"strings"

	cfgpkg "github.com/hjun1052/xgit/internal/config"
	"github.com/hjun1052/xgit/internal/gitutil"
	"github.com/hjun1052/xgit/internal/ui"
)

type RebaseOptions struct {
	Onto        string
	AutoResolve bool
	AutoApply   bool
	Abort       bool
	Runtime     RuntimeOptions
}

// rebaseMaxRounds limits automatic conflict-resolution cycles during rebase.
// Tests can override this value temporarily for deterministic branch coverage.
var rebaseMaxRounds = 50

func RunRebase(ctx context.Context, cfg *cfgpkg.Config, opts RebaseOptions) error {
	if err := gitutil.EnsureRepository(); err != nil {
		return err
	}

	if opts.Abort {
		if err := gitutil.RebaseAbort(); err != nil {
			return err
		}
		fmt.Println(ui.Success("Rebase aborted."))
		return nil
	}

	inProgress, err := gitutil.RebaseInProgress()
	if err != nil {
		return err
	}

	onto := strings.TrimSpace(opts.Onto)
	if !inProgress {
		if onto == "" {
			return fmt.Errorf("provide rebase target (e.g. xgit rebase main) or use --abort")
		}
		fmt.Printf("%s\n", ui.Accent(fmt.Sprintf("Starting rebase onto %s...", onto)))
		if err := gitutil.RebaseStart(onto); err != nil {
			stillInProgress, stateErr := gitutil.RebaseInProgress()
			if stateErr != nil {
				return err
			}
			if !stillInProgress {
				return err
			}
			fmt.Println(ui.Warning("Rebase stopped due to conflicts. Attempting AI conflict resolution..."))
			inProgress = true
		} else {
			fmt.Println(ui.Success("Rebase completed without conflicts."))
			return nil
		}
	}

	if !opts.AutoResolve {
		return fmt.Errorf("rebase in progress; rerun with --auto-resolve to resolve conflicts automatically")
	}

	for round := 1; round <= rebaseMaxRounds; round++ {
		stillInProgress, err := gitutil.RebaseInProgress()
		if err != nil {
			return err
		}
		if !stillInProgress {
			fmt.Println(ui.Success("Rebase completed successfully."))
			return nil
		}

		conflicts, err := gitutil.ConflictedFiles()
		if err != nil {
			return err
		}
		if len(conflicts) > 0 {
			fmt.Printf("%s\n", ui.Warning(fmt.Sprintf("Rebase round %d: resolving %d conflict(s)...", round, len(conflicts))))
			if err := RunMerge(ctx, cfg, MergeOptions{
				AutoApply: opts.AutoApply,
				Format:    "md",
				Runtime:   opts.Runtime,
			}); err != nil {
				return err
			}
		}

		if err := gitutil.RebaseContinue(); err != nil {
			stillInProgress, stateErr := gitutil.RebaseInProgress()
			if stateErr != nil {
				return err
			}
			if stillInProgress {
				remaining, _ := gitutil.ConflictedFiles()
				if len(remaining) > 0 {
					continue
				}
				return fmt.Errorf("git rebase --continue failed while rebase is still in progress: %w", err)
			}
			return err
		}
	}

	return fmt.Errorf("rebase did not finish after %d rounds", rebaseMaxRounds)
}
