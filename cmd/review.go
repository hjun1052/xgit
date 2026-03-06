package cmd

import (
	"context"

	cfgpkg "github.com/hjun1052/xgit/internal/config"
	"github.com/hjun1052/xgit/internal/workflow"
	"github.com/spf13/cobra"
)

func newReviewCommand() *cobra.Command {
	var base string
	var format string

	cmd := &cobra.Command{
		Use:   "review",
		Short: "AI review for diff",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := cfgpkg.Load()
			if err != nil {
				return err
			}
			return workflow.RunReview(context.Background(), cfg, workflow.ReviewOptions{
				Base:    base,
				Format:  format,
				Runtime: runtimeOptions(cmd),
			})
		},
	}

	cmd.Flags().StringVar(&base, "base", "main", "Base branch or revision")
	cmd.Flags().StringVar(&format, "format", "md", "Output format: md|json")
	return cmd
}
