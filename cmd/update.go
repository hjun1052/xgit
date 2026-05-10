package cmd

import (
	"context"

	"github.com/hjun1052/xgit/internal/workflow"
	"github.com/spf13/cobra"
)

func newUpdateCommand() *cobra.Command {
	var repo string
	var releaseVersion string
	var checkOnly bool
	var autoApply bool

	cmd := &cobra.Command{
		Use:   "update",
		Short: "Check for xgit release updates",
		RunE: func(cmd *cobra.Command, args []string) error {
			return workflow.RunUpdate(context.Background(), workflow.UpdateOptions{
				Repo:        repo,
				Version:     releaseVersion,
				CheckOnly:   checkOnly,
				AutoApply:   autoApply,
				CurrentPath: "",
			})
		},
	}

	cmd.Flags().StringVar(&repo, "repo", "hjun1052/xgit", "GitHub repository in owner/name format")
	cmd.Flags().StringVar(&releaseVersion, "version", "latest", "Release tag to check (default: latest)")
	cmd.Flags().BoolVar(&checkOnly, "check", false, "Only check whether an update is available")
	cmd.Flags().BoolVar(&autoApply, "yes", false, "Deprecated; automatic self-update is disabled")
	return cmd
}
