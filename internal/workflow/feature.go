package workflow

import (
	"context"
	"fmt"
	"strings"

	cfgpkg "github.com/hjun1052/xgit/internal/config"
	"github.com/hjun1052/xgit/internal/gitutil"
)

type FeatureStashOptions struct {
	Name  string
	Paths []string
}

type FeaturePopOptions struct {
	Name string
	Drop bool
}

func RunFeatureStash(_ context.Context, _ *cfgpkg.Config, opts FeatureStashOptions) error {
	if err := gitutil.EnsureRepository(); err != nil {
		return err
	}
	if err := gitutil.StashFeature(opts.Name, opts.Paths); err != nil {
		return err
	}
	fmt.Printf("Feature stash created: %s\n", opts.Name)
	return nil
}

func RunFeaturePop(_ context.Context, _ *cfgpkg.Config, opts FeaturePopOptions) error {
	if err := gitutil.EnsureRepository(); err != nil {
		return err
	}
	ref, err := gitutil.FindFeatureStashRef(opts.Name)
	if err != nil {
		return err
	}
	if err := gitutil.ApplyStash(ref, opts.Drop); err != nil {
		return err
	}
	action := "applied"
	if opts.Drop {
		action = "popped"
	}
	fmt.Printf("Feature stash %s: %s (%s)\n", action, opts.Name, ref)
	return nil
}

func RunFeatureList(_ context.Context, _ *cfgpkg.Config) error {
	if err := gitutil.EnsureRepository(); err != nil {
		return err
	}
	stashes, err := gitutil.ListFeatureStashes()
	if err != nil {
		return err
	}
	if len(stashes) == 0 {
		fmt.Println("No xgit feature stashes")
		return nil
	}
	fmt.Println("xgit feature stashes:")
	for _, line := range stashes {
		fmt.Printf("- %s\n", strings.TrimSpace(line))
	}
	return nil
}
