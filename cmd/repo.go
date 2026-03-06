package cmd

import (
	"context"

	cfgpkg "github.com/hjun1052/xgit/internal/config"
	"github.com/hjun1052/xgit/internal/workflow"
	"github.com/spf13/cobra"
)

func newRepoCommand() *cobra.Command {
	repoCmd := &cobra.Command{
		Use:   "repo",
		Short: "Repository structure operations",
	}

	var branch string
	var squash bool
	mergeCmd := &cobra.Command{
		Use:   "merge <repo-url-or-path> <prefix-dir>",
		Short: "Merge another repository into this repo using git subtree",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := cfgpkg.Load()
			if err != nil {
				return err
			}
			return workflow.RunRepoMerge(context.Background(), cfg, workflow.RepoMergeOptions{
				RepoURL: args[0],
				Prefix:  args[1],
				Branch:  branch,
				Squash:  squash,
			})
		},
	}
	mergeCmd.Flags().StringVar(&branch, "branch", "main", "Source branch")
	mergeCmd.Flags().BoolVar(&squash, "squash", true, "Squash subtree history")

	var splitBranch string
	separateCmd := &cobra.Command{
		Use:   "separate <prefix-dir>",
		Short: "Split subdirectory into a dedicated branch",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := cfgpkg.Load()
			if err != nil {
				return err
			}
			return workflow.RunRepoSeparate(context.Background(), cfg, workflow.RepoSeparateOptions{
				Prefix: args[0],
				Branch: splitBranch,
			})
		},
	}
	separateCmd.Flags().StringVar(&splitBranch, "branch", "xgit-split", "Output branch name")

	repoCmd.AddCommand(mergeCmd, separateCmd)
	return repoCmd
}
