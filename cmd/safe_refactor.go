package cmd

import (
	"context"

	cfgpkg "github.com/hjun1052/xgit/internal/config"
	"github.com/hjun1052/xgit/internal/workflow"
	"github.com/spf13/cobra"
)

func newSafeRefactorCommand() *cobra.Command {
	var base string
	var focus string
	var autoApply bool
	var noRollback bool

	cmd := &cobra.Command{
		Use:   "safe-refactor",
		Short: "Apply conservative AI refactor with validation and rollback",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := cfgpkg.Load()
			if err != nil {
				return err
			}
			return workflow.RunSafeRefactor(context.Background(), cfg, workflow.SafeRefactorOptions{
				Base:       base,
				Focus:      focus,
				AutoApply:  autoApply,
				NoRollback: noRollback,
				Runtime:    runtimeOptions(cmd),
			})
		},
	}

	cmd.Flags().StringVar(&base, "base", "main", "Base branch/revision to diff against")
	cmd.Flags().StringVar(&focus, "focus", "structure", "Refactor focus (structure|readability|performance|all)")
	cmd.Flags().BoolVar(&autoApply, "auto-apply", false, "Apply generated patch automatically")
	cmd.Flags().BoolVar(&noRollback, "no-rollback", false, "Do not rollback when validation fails")
	return cmd
}
