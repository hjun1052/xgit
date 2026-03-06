package cmd

import (
	"context"

	cfgpkg "github.com/hjun1052/xgit/internal/config"
	"github.com/hjun1052/xgit/internal/workflow"
	"github.com/spf13/cobra"
)

func newFeatureCommand() *cobra.Command {
	featureCmd := &cobra.Command{
		Use:   "feature",
		Short: "Feature-focused stash/pop workflows",
	}

	featureCmd.AddCommand(&cobra.Command{
		Use:   "stash <feature> [path ...]",
		Short: "Create named feature stash",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := cfgpkg.Load()
			if err != nil {
				return err
			}
			paths := []string{}
			if len(args) > 1 {
				paths = args[1:]
			}
			return workflow.RunFeatureStash(context.Background(), cfg, workflow.FeatureStashOptions{
				Name:  args[0],
				Paths: paths,
			})
		},
	})

	featureCmd.AddCommand(&cobra.Command{
		Use:   "pop <feature>",
		Short: "Pop named feature stash (apply + drop)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := cfgpkg.Load()
			if err != nil {
				return err
			}
			return workflow.RunFeaturePop(context.Background(), cfg, workflow.FeaturePopOptions{
				Name: args[0],
				Drop: true,
			})
		},
	})

	featureCmd.AddCommand(&cobra.Command{
		Use:   "apply <feature>",
		Short: "Apply named feature stash without dropping",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := cfgpkg.Load()
			if err != nil {
				return err
			}
			return workflow.RunFeaturePop(context.Background(), cfg, workflow.FeaturePopOptions{
				Name: args[0],
				Drop: false,
			})
		},
	})

	featureCmd.AddCommand(&cobra.Command{
		Use:   "list",
		Short: "List xgit feature stashes",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := cfgpkg.Load()
			if err != nil {
				return err
			}
			return workflow.RunFeatureList(context.Background(), cfg)
		},
	})

	return featureCmd
}
