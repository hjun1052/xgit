package cmd

import (
	"context"

	cfgpkg "github.com/hjun1052/xgit/internal/config"
	"github.com/hjun1052/xgit/internal/workflow"
	"github.com/spf13/cobra"
)

func newDocCommand() *cobra.Command {
	var write bool
	var path string

	cmd := &cobra.Command{
		Use:   "doc",
		Short: "Generate repository documentation with AI",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := cfgpkg.Load()
			if err != nil {
				return err
			}
			return workflow.RunDoc(context.Background(), cfg, workflow.DocOptions{
				WriteToFile: write,
				Path:        path,
				Runtime:     runtimeOptions(cmd),
			})
		},
	}

	cmd.Flags().BoolVar(&write, "write", false, "Write generated docs to file")
	cmd.Flags().StringVar(&path, "path", "README.md", "Target file path for --write")
	return cmd
}
