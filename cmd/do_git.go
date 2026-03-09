package cmd

import (
	"context"
	"strings"

	cfgpkg "github.com/hjun1052/xgit/internal/config"
	"github.com/hjun1052/xgit/internal/workflow"
	"github.com/spf13/cobra"
)

func newDoGitCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "do-git <goal...>",
		Short: "Recommend a git command set from natural language",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := cfgpkg.Load()
			if err != nil {
				return err
			}
			return workflow.RunDoGit(context.Background(), cfg, workflow.DoGitOptions{
				Goal:    strings.Join(args, " "),
				Runtime: runtimeOptions(cmd),
			})
		},
	}
}
