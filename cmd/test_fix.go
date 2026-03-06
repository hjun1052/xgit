package cmd

import (
	"context"

	cfgpkg "github.com/hjun1052/xgit/internal/config"
	"github.com/hjun1052/xgit/internal/workflow"
	"github.com/spf13/cobra"
)

func newTestFixCommand() *cobra.Command {
	var testCmd string
	var autoApply bool

	cmd := &cobra.Command{
		Use:   "test-fix",
		Short: "Run tests and attempt automatic fix with AI",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := cfgpkg.Load()
			if err != nil {
				return err
			}
			return workflow.RunTestFix(context.Background(), cfg, workflow.TestFixOptions{
				TestCmd:   testCmd,
				AutoApply: autoApply,
				Runtime:   runtimeOptions(cmd),
			})
		},
	}

	cmd.Flags().StringVar(&testCmd, "test", "", "Test command (optional; auto-detected if empty)")
	cmd.Flags().BoolVar(&autoApply, "auto-apply", false, "Apply generated patch automatically")
	return cmd
}
