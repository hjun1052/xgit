package cmd

import (
	"github.com/hjun1052/xgit/internal/workflow"
	"github.com/spf13/cobra"
)

func runtimeOptions(cmd *cobra.Command) workflow.RuntimeOptions {
	provider, _ := cmd.Flags().GetString("provider")
	model, _ := cmd.Flags().GetString("model")
	return workflow.RuntimeOptions{
		Provider: provider,
		Model:    model,
	}
}
