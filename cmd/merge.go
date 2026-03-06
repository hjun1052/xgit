package cmd

import (
	"context"

	cfgpkg "github.com/hjun1052/xgit/internal/config"
	"github.com/hjun1052/xgit/internal/workflow"
	"github.com/spf13/cobra"
)

func newMergeCommand() *cobra.Command {
	var autoApply bool
	var format string
	var direction string
	var guidance string
	var allowOutOfScope bool

	cmd := &cobra.Command{
		Use:   "merge",
		Short: "Resolve merge conflicts with AI",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := cfgpkg.Load()
			if err != nil {
				return err
			}
			return workflow.RunMerge(context.Background(), cfg, workflow.MergeOptions{
				AutoApply:       autoApply,
				Format:          format,
				Direction:       direction,
				Guidance:        guidance,
				AllowOutOfScope: allowOutOfScope,
				Runtime:         runtimeOptions(cmd),
			})
		},
	}

	cmd.Flags().BoolVar(&autoApply, "auto-apply", false, "Apply generated patch automatically")
	cmd.Flags().StringVar(&format, "format", "md", "Output format: md|json")
	cmd.Flags().StringVar(&direction, "direction", "balanced", "Merge preference: balanced|ours|theirs")
	cmd.Flags().StringVar(&guidance, "guidance", "", "Extra merge guidance/instructions for AI")
	cmd.Flags().BoolVar(&allowOutOfScope, "allow-out-of-scope", false, "Allow AI merge patch to touch files beyond conflicted files")
	return cmd
}
