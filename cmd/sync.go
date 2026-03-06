package cmd

import (
	"context"

	cfgpkg "github.com/hjun1052/xgit/internal/config"
	"github.com/hjun1052/xgit/internal/workflow"
	"github.com/spf13/cobra"
)

func newSyncCommand() *cobra.Command {
	var writeReport bool
	var fix bool

	cmd := &cobra.Command{
		Use:   "sync",
		Short: "Inspect environment and generate setup report",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := cfgpkg.Load()
			if err != nil {
				return err
			}
			return workflow.RunSync(context.Background(), cfg, workflow.SyncOptions{
				WriteReport: writeReport,
				Fix:         fix,
			})
		},
	}

	cmd.Flags().BoolVar(&writeReport, "write-report", true, "Write .xgit/sync-report.md")
	cmd.Flags().BoolVar(&fix, "fix", false, "Generate helper files (e.g. .env.example)")
	return cmd
}
