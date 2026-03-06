package workflow

import (
	"context"
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	cfgpkg "github.com/hjun1052/xgit/internal/config"
	"github.com/hjun1052/xgit/internal/gitutil"
	"github.com/hjun1052/xgit/internal/model"
	"github.com/hjun1052/xgit/internal/prompt"
)

type ExplainCommitOptions struct {
	Hash    string
	Runtime RuntimeOptions
}

type ExplainFileOptions struct {
	Path    string
	Runtime RuntimeOptions
}

type ExplainHistoryOptions struct {
	Range   string
	Limit   int
	Runtime RuntimeOptions
}

type WhyOptions struct {
	Symbol  string
	Runtime RuntimeOptions
}

type MapOptions struct{}

func RunExplainCommit(ctx context.Context, cfg *cfgpkg.Config, opts ExplainCommitOptions) error {
	if err := gitutil.EnsureRepository(); err != nil {
		return err
	}
	commitPatch, err := gitutil.ShowCommit(opts.Hash)
	if err != nil {
		return err
	}

	provider, err := loadProvider(ctx, cfg, opts.Runtime)
	if err != nil {
		return err
	}
	system, user := prompt.ExplainCommitPrompt(opts.Hash, truncate(commitPatch, 20000))
	resp, err := generateWithRetry(ctx, provider, model.Request{
		Task:         "explain-commit",
		SystemPrompt: system,
		UserPrompt:   user,
	})
	if err != nil {
		return err
	}
	fmt.Println(strings.TrimSpace(resp.Text))
	return nil
}

func RunExplainFile(ctx context.Context, cfg *cfgpkg.Config, opts ExplainFileOptions) error {
	if err := gitutil.EnsureRepository(); err != nil {
		return err
	}
	if gitutil.IsLikelyBinaryFile(opts.Path) {
		return fmt.Errorf("%s appears to be a binary/non-text file; explain file supports text sources only", opts.Path)
	}
	content, err := gitutil.ReadFile(opts.Path)
	if err != nil {
		return err
	}
	history, _ := gitutil.FileHistory(opts.Path, 20)

	provider, err := loadProvider(ctx, cfg, opts.Runtime)
	if err != nil {
		return err
	}
	system, user := prompt.ExplainFilePrompt(opts.Path, truncate(content, 20000), history)
	resp, err := generateWithRetry(ctx, provider, model.Request{
		Task:         "explain-file",
		SystemPrompt: system,
		UserPrompt:   user,
	})
	if err != nil {
		return err
	}
	fmt.Println(strings.TrimSpace(resp.Text))
	return nil
}

func RunExplainHistory(ctx context.Context, cfg *cfgpkg.Config, opts ExplainHistoryOptions) error {
	if err := gitutil.EnsureRepository(); err != nil {
		return err
	}
	if opts.Limit <= 0 {
		opts.Limit = 30
	}

	history, err := gitutil.CommitHistory(opts.Limit, opts.Range)
	if err != nil {
		return err
	}
	if strings.TrimSpace(history) == "" {
		return fmt.Errorf("no commits found for the requested history scope")
	}

	provider, err := loadProvider(ctx, cfg, opts.Runtime)
	if err != nil {
		return err
	}
	system, user := prompt.ExplainHistoryPrompt(opts.Range, truncate(history, 30000))
	resp, err := generateWithRetry(ctx, provider, model.Request{
		Task:         "explain-history",
		SystemPrompt: system,
		UserPrompt:   user,
	})
	if err != nil {
		return err
	}
	fmt.Println(strings.TrimSpace(resp.Text))
	return nil
}

func RunWhy(ctx context.Context, cfg *cfgpkg.Config, opts WhyOptions) error {
	if err := gitutil.EnsureRepository(); err != nil {
		return err
	}
	pickaxe, _ := gitutil.PickaxeHistory(opts.Symbol, 30)
	hits, _ := gitutil.GrepSymbol(opts.Symbol)

	provider, err := loadProvider(ctx, cfg, opts.Runtime)
	if err != nil {
		return err
	}
	system, user := prompt.WhySymbolPrompt(opts.Symbol, truncate(pickaxe, 12000), truncate(hits, 12000))
	resp, err := generateWithRetry(ctx, provider, model.Request{
		Task:         "why-symbol",
		SystemPrompt: system,
		UserPrompt:   user,
	})
	if err != nil {
		return err
	}
	fmt.Println(strings.TrimSpace(resp.Text))
	return nil
}

func RunMap(_ context.Context, _ *cfgpkg.Config, _ MapOptions) error {
	if err := gitutil.EnsureRepository(); err != nil {
		return err
	}
	files, err := gitutil.TrackedFiles()
	if err != nil {
		return err
	}
	if len(files) == 0 {
		fmt.Println("No tracked files")
		return nil
	}

	byRoot := map[string]int{}
	byExt := map[string]int{}
	for _, file := range files {
		root := strings.Split(file, "/")[0]
		if root == "" {
			root = "."
		}
		byRoot[root]++

		ext := strings.ToLower(filepath.Ext(file))
		if ext == "" {
			ext = "(none)"
		}
		byExt[ext]++
	}

	fmt.Println("# Repo map")
	fmt.Printf("Tracked files: %d\n\n", len(files))
	fmt.Println("## Top-level directories")
	printSortedMap(byRoot)
	fmt.Println("\n## File extensions")
	printSortedMap(byExt)
	return nil
}

func printSortedMap(m map[string]int) {
	type kv struct {
		Key   string
		Value int
	}
	items := make([]kv, 0, len(m))
	for k, v := range m {
		items = append(items, kv{k, v})
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].Value == items[j].Value {
			return items[i].Key < items[j].Key
		}
		return items[i].Value > items[j].Value
	})
	for _, item := range items {
		fmt.Printf("- %s: %d\n", item.Key, item.Value)
	}
}

func truncate(s string, max int) string {
	s = strings.TrimSpace(s)
	if len(s) <= max {
		return s
	}
	if max < 10 {
		return s[:max]
	}
	return s[:max] + "\n...[truncated]"
}
