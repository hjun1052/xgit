package cmd

import (
	"context"

	cfgpkg "github.com/hjun1052/xgit/internal/config"
	"github.com/hjun1052/xgit/internal/workflow"
	"github.com/spf13/cobra"
)

func newExplainCommand() *cobra.Command {
	explainCmd := &cobra.Command{
		Use:   "explain",
		Short: "Explain commits or files",
	}

	explainCmd.AddCommand(&cobra.Command{
		Use:   "commit <hash>",
		Short: "Explain what a commit does",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := cfgpkg.Load()
			if err != nil {
				return err
			}
			return workflow.RunExplainCommit(context.Background(), cfg, workflow.ExplainCommitOptions{
				Hash:    args[0],
				Runtime: runtimeOptions(cmd),
			})
		},
	})

	explainCmd.AddCommand(&cobra.Command{
		Use:   "file <path>",
		Short: "Explain file responsibility",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := cfgpkg.Load()
			if err != nil {
				return err
			}
			return workflow.RunExplainFile(context.Background(), cfg, workflow.ExplainFileOptions{
				Path:    args[0],
				Runtime: runtimeOptions(cmd),
			})
		},
	})

	var historyLimit int
	historyCmd := &cobra.Command{
		Use:   "history [rev-range]",
		Short: "Explain git history trends and turning points",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := cfgpkg.Load()
			if err != nil {
				return err
			}
			revRange := ""
			if len(args) == 1 {
				revRange = args[0]
			}
			return workflow.RunExplainHistory(context.Background(), cfg, workflow.ExplainHistoryOptions{
				Range:   revRange,
				Limit:   historyLimit,
				Runtime: runtimeOptions(cmd),
			})
		},
	}
	historyCmd.Flags().IntVar(&historyLimit, "limit", 30, "Maximum number of commits to analyze")
	explainCmd.AddCommand(historyCmd)

	return explainCmd
}
