package cmd

import (
	"context"

	cfgpkg "github.com/hjun1052/xgit/internal/config"
	"github.com/hjun1052/xgit/internal/workflow"
	"github.com/spf13/cobra"
)

func newHistDebugCommand() *cobra.Command {
	var goodRev string
	var badRev string
	var testCmd string
	var autoApply bool
	var format string
	var flakyRetries int

	cmd := &cobra.Command{
		Use:   "hist-debug",
		Short: "Find and explain regression commit with bisect + AI",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := cfgpkg.Load()
			if err != nil {
				return err
			}
			return workflow.RunHistDebug(context.Background(), cfg, workflow.HistDebugOptions{
				GoodRev:      goodRev,
				BadRev:       badRev,
				TestCmd:      testCmd,
				AutoApply:    autoApply,
				Format:       format,
				FlakyRetries: flakyRetries,
				Runtime:      runtimeOptions(cmd),
			})
		},
	}

	cmd.Flags().StringVar(&goodRev, "good", "", "Known good revision")
	cmd.Flags().StringVar(&badRev, "bad", "", "Known bad revision")
	cmd.Flags().StringVar(&testCmd, "test", "", "Failing test command used by git bisect run")
	cmd.Flags().BoolVar(&autoApply, "auto-apply", false, "Apply model-generated patch automatically when present")
	cmd.Flags().StringVar(&format, "format", "md", "Output format: md|json")
	cmd.Flags().IntVar(&flakyRetries, "flaky-retries", 3, "Re-run bisect test this many times and use majority vote (1 disables flaky handling)")
	_ = cmd.MarkFlagRequired("good")
	_ = cmd.MarkFlagRequired("bad")
	_ = cmd.MarkFlagRequired("test")
	return cmd
}
