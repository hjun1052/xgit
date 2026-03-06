package workflow

import (
	"context"
	"fmt"
	"path"
	"strings"

	cfgpkg "github.com/hjun1052/xgit/internal/config"
	"github.com/hjun1052/xgit/internal/gitutil"
)

type RepoMergeOptions struct {
	RepoURL string
	Prefix  string
	Branch  string
	Squash  bool
}

type RepoSeparateOptions struct {
	Prefix string
	Branch string
}

func RunRepoMerge(_ context.Context, _ *cfgpkg.Config, opts RepoMergeOptions) error {
	repoURL := strings.TrimSpace(opts.RepoURL)
	if repoURL == "" {
		return fmt.Errorf("repo url/path is required")
	}
	prefix, err := validateRepoPrefix(opts.Prefix)
	if err != nil {
		return err
	}

	if err := gitutil.EnsureRepository(); err != nil {
		return err
	}
	branch := strings.TrimSpace(opts.Branch)
	if branch == "" {
		branch = "main"
	}
	args := []string{"subtree", "add", "--prefix", prefix, repoURL, branch}
	if opts.Squash {
		args = append(args, "--squash")
	}
	fmt.Printf("Running: git %v\n", args)
	if err := gitutil.RunGitStreaming(args...); err != nil {
		return err
	}
	fmt.Println("Repo merge completed via git subtree add.")
	return nil
}

func RunRepoSeparate(_ context.Context, _ *cfgpkg.Config, opts RepoSeparateOptions) error {
	prefix, err := validateRepoPrefix(opts.Prefix)
	if err != nil {
		return err
	}

	if err := gitutil.EnsureRepository(); err != nil {
		return err
	}
	branch := strings.TrimSpace(opts.Branch)
	if branch == "" {
		branch = "split-branch"
	}
	args := []string{"subtree", "split", "--prefix", prefix, "-b", branch}
	fmt.Printf("Running: git %v\n", args)
	if err := gitutil.RunGitStreaming(args...); err != nil {
		return err
	}
	fmt.Printf("Repo separate completed. New branch: %s\n", branch)
	return nil
}

// validateRepoPrefix verifies and normalizes subtree path prefixes.
// Prefix must be a relative repository path and must not traverse upward.
func validateRepoPrefix(prefix string) (string, error) {
	prefix = strings.TrimSpace(prefix)
	if prefix == "" {
		return "", fmt.Errorf("prefix is required")
	}
	normalized := strings.ReplaceAll(prefix, "\\", "/")
	clean := path.Clean(normalized)
	if clean == "." || clean == "/" || strings.HasPrefix(clean, "../") || strings.Contains(clean, "/../") {
		return "", fmt.Errorf("invalid prefix %q: must stay within repository", prefix)
	}
	if strings.HasPrefix(clean, "/") {
		return "", fmt.Errorf("invalid prefix %q: absolute paths are not allowed", prefix)
	}
	return clean, nil
}
