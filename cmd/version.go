package cmd

import (
	"fmt"

	versionpkg "github.com/hjun1052/xgit/internal/version"
	"github.com/spf13/cobra"
)

func newVersionCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print xgit version",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("xgit %s (commit=%s date=%s)\n", versionpkg.Version, versionpkg.Commit, versionpkg.Date)
		},
	}
}
