package cmd

import (
	"context"

	cfgpkg "github.com/hjun1052/xgit/internal/config"
	"github.com/hjun1052/xgit/internal/workflow"
	"github.com/spf13/cobra"
)

func newRebaseCommand() *cobra.Command {
	var autoResolve bool
	var autoApply bool
	var abort bool

	cmd := &cobra.Command{
		Use:   "rebase [onto]",
		Short: "Rebase with AI-assisted conflict resolution",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := cfgpkg.Load()
			if err != nil {
				return err
			}
			onto := ""
			if len(args) == 1 {
				onto = args[0]
			}
			return workflow.RunRebase(context.Background(), cfg, workflow.RebaseOptions{
				Onto:        onto,
				AutoResolve: autoResolve,
				AutoApply:   autoApply,
				Abort:       abort,
				Runtime:     runtimeOptions(cmd),
			})
		},
	}

	cmd.Flags().BoolVar(&autoResolve, "auto-resolve", true, "Automatically resolve rebase conflicts using xgit merge")
	cmd.Flags().BoolVar(&autoApply, "auto-apply", false, "Apply merge patches without per-conflict confirmation")
	cmd.Flags().BoolVar(&abort, "abort", false, "Abort in-progress rebase")
	return cmd
}
