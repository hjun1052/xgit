package cmd

import (
	"context"

	cfgpkg "github.com/hjun1052/xgit/internal/config"
	"github.com/hjun1052/xgit/internal/workflow"
	"github.com/spf13/cobra"
)

func newPRSplitCommand() *cobra.Command {
	var base string
	var apply bool
	var prefix string
	var force bool

	cmd := &cobra.Command{
		Use:   "pr-split",
		Short: "Split current branch changes into logical PR chunks",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := cfgpkg.Load()
			if err != nil {
				return err
			}
			return workflow.RunPRSplit(context.Background(), cfg, workflow.PRSplitOptions{
				Base:    base,
				Apply:   apply,
				Prefix:  prefix,
				Force:   force,
				Runtime: runtimeOptions(cmd),
			})
		},
	}

	cmd.Flags().StringVar(&base, "base", "main", "Base branch/revision to compare against")
	cmd.Flags().BoolVar(&apply, "apply", false, "Create split branches and commits from the generated plan")
	cmd.Flags().StringVar(&prefix, "prefix", "split", "Branch name prefix when using --apply")
	cmd.Flags().BoolVar(&force, "force", false, "Reset split branches if they already exist (uses git checkout -B)")
	return cmd
}
