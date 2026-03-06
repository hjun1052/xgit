package cmd

import (
	"context"

	cfgpkg "github.com/hjun1052/xgit/internal/config"
	"github.com/hjun1052/xgit/internal/workflow"
	"github.com/spf13/cobra"
)

func newEnhanceCommand() *cobra.Command {
	var base string
	var focus string
	var autoApply bool

	cmd := &cobra.Command{
		Use:   "enhance",
		Short: "Analyze diff and propose code improvements",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := cfgpkg.Load()
			if err != nil {
				return err
			}
			return workflow.RunEnhance(context.Background(), cfg, workflow.EnhanceOptions{
				Base:      base,
				Focus:     focus,
				AutoApply: autoApply,
				Runtime:   runtimeOptions(cmd),
			})
		},
	}

	cmd.Flags().StringVar(&base, "base", "", "Base revision for diff (default: working changes vs HEAD)")
	cmd.Flags().StringVar(&focus, "focus", "all", "Enhancement focus: all|performance|readability|structure")
	cmd.Flags().BoolVar(&autoApply, "auto-apply", false, "Apply generated enhancement patch automatically")
	return cmd
}
