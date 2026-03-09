package cmd

import (
	"context"

	cfgpkg "github.com/hjun1052/xgit/internal/config"
	"github.com/hjun1052/xgit/internal/workflow"
	"github.com/spf13/cobra"
)

func newCompareCommand() *cobra.Command {
	var format string
	var paths []string

	cmd := &cobra.Command{
		Use:   "compare <left> [right]",
		Short: "Compare revisions with AI summary",
		Args:  cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := cfgpkg.Load()
			if err != nil {
				return err
			}

			left := args[0]
			right := ""
			if len(args) == 2 {
				right = args[1]
			}

			return workflow.RunCompare(context.Background(), cfg, workflow.CompareOptions{
				Left:    left,
				Right:   right,
				Paths:   paths,
				Format:  format,
				Runtime: runtimeOptions(cmd),
			})
		},
	}

	cmd.Flags().StringVar(&format, "format", "md", "Output format: md|json")
	cmd.Flags().StringArrayVar(&paths, "path", nil, "Limit comparison to specific path(s)")
	return cmd
}
