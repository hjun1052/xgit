package cmd

import (
	"context"

	cfgpkg "github.com/hjun1052/xgit/internal/config"
	"github.com/hjun1052/xgit/internal/workflow"
	"github.com/spf13/cobra"
)

func newMapCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "map",
		Short: "Show repository structure summary",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := cfgpkg.Load()
			if err != nil {
				return err
			}
			return workflow.RunMap(context.Background(), cfg, workflow.MapOptions{})
		},
	}
}
