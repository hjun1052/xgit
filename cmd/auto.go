package cmd

import (
	"context"

	cfgpkg "github.com/hjun1052/xgit/internal/config"
	"github.com/hjun1052/xgit/internal/workflow"
	"github.com/spf13/cobra"
)

func newAutoCommand() *cobra.Command {
	var base string
	var testCmd string
	var aggressive bool

	cmd := &cobra.Command{
		Use:   "auto",
		Short: "Run xgit automation pipeline based on repo state",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := cfgpkg.Load()
			if err != nil {
				return err
			}
			return workflow.RunAuto(context.Background(), cfg, workflow.AutoOptions{
				Base:       base,
				TestCmd:    testCmd,
				Aggressive: aggressive,
				Runtime:    runtimeOptions(cmd),
			})
		},
	}

	cmd.Flags().StringVar(&base, "base", "main", "Base branch/revision for auto review when diff exists")
	cmd.Flags().StringVar(&testCmd, "test", "", "Override test command for auto pre-check")
	cmd.Flags().BoolVar(&aggressive, "aggressive", false, "Automatically apply patches in merge/test-fix steps (higher risk)")
	return cmd
}
