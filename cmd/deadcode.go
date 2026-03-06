package cmd

import (
	"context"

	cfgpkg "github.com/hjun1052/xgit/internal/config"
	"github.com/hjun1052/xgit/internal/workflow"
	"github.com/spf13/cobra"
)

func newDeadcodeCommand() *cobra.Command {
	var lang string
	var includeExported bool
	var max int

	cmd := &cobra.Command{
		Use:   "deadcode",
		Short: "Find probable dead/unused code candidates (heuristic)",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := cfgpkg.Load()
			if err != nil {
				return err
			}
			return workflow.RunDeadcode(context.Background(), cfg, workflow.DeadcodeOptions{
				Lang:            lang,
				IncludeExported: includeExported,
				Max:             max,
			})
		},
	}

	cmd.Flags().StringVar(&lang, "lang", "", "Language (go|ts|js|py). Auto-detected if omitted")
	cmd.Flags().BoolVar(&includeExported, "include-exported", false, "Include exported/public symbols")
	cmd.Flags().IntVar(&max, "max", 100, "Maximum candidates to print")
	return cmd
}
