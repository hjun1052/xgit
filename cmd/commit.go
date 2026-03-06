package cmd

import (
	"context"

	cfgpkg "github.com/hjun1052/xgit/internal/config"
	"github.com/hjun1052/xgit/internal/workflow"
	"github.com/spf13/cobra"
)

func newCommitCommand() *cobra.Command {
	var apply bool
	var diffRange string

	cmd := &cobra.Command{
		Use:   "commit",
		Short: "Generate commit message and optionally commit staged changes",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := cfgpkg.Load()
			if err != nil {
				return err
			}
			return workflow.RunCommit(context.Background(), cfg, workflow.CommitOptions{
				Apply:             apply,
				Range:             diffRange,
				InteractivePrompt: true,
				Runtime:           runtimeOptions(cmd),
			})
		},
	}

	cmd.Flags().BoolVar(&apply, "apply", false, "Create git commit immediately with generated message (skip y/m/n prompt)")
	cmd.Flags().StringVar(&diffRange, "range", "", "Diff range (e.g. main...HEAD). Empty uses staged diff")
	return cmd
}
