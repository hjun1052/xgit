package main

import (
	"fmt"
	"os"

	"github.com/hjun1052/xgit/cmd"
	"github.com/hjun1052/xgit/internal/ui"
)

func main() {
	if err := cmd.NewRootCommand().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, ui.ErrorErr("error:"), err)
		os.Exit(1)
	}
}
