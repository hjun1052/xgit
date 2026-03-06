package cmd

import (
	"context"

	cfgpkg "github.com/hjun1052/xgit/internal/config"
	"github.com/hjun1052/xgit/internal/workflow"
	"github.com/spf13/cobra"
)

func newWhyCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "why <symbol>",
		Short: "Explain why a symbol exists using history",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := cfgpkg.Load()
			if err != nil {
				return err
			}
			return workflow.RunWhy(context.Background(), cfg, workflow.WhyOptions{
				Symbol:  args[0],
				Runtime: runtimeOptions(cmd),
			})
		},
	}
}
