package workflow

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"

	cfgpkg "github.com/hjun1052/xgit/internal/config"
	"github.com/hjun1052/xgit/internal/gitutil"
	"github.com/hjun1052/xgit/internal/model"
	"github.com/hjun1052/xgit/internal/prompt"
	"github.com/hjun1052/xgit/internal/ui"
)

type PRSplitOptions struct {
	Base    string
	Apply   bool
	Prefix  string
	Force   bool
	Runtime RuntimeOptions
}

type prSplitPlan struct {
	Summary string         `json:"summary"`
	Splits  []prSplitChunk `json:"splits"`
}

type prSplitChunk struct {
	Name      string   `json:"name"`
	Message   string   `json:"message"`
	Rationale string   `json:"rationale"`
	Files     []string `json:"files"`
}

func RunPRSplit(ctx context.Context, cfg *cfgpkg.Config, opts PRSplitOptions) error {
	if err := gitutil.EnsureRepository(); err != nil {
		return err
	}

	base := strings.TrimSpace(opts.Base)
	if base == "" {
		base = "main"
	}
	changedFiles, err := gitutil.BaseChangedFiles(base)
	if err != nil {
		return err
	}
	if len(changedFiles) == 0 {
		return fmt.Errorf("no changed files between %s and HEAD", base)
	}
	diff, err := gitutil.BaseDiff(base)
	if err != nil {
		return err
	}
	diffForPrompt, truncated := truncateForPrompt(diff, 60000)
	if truncated {
		warnPromptTruncation("pr-split diff", len(diff), 60000)
	}

	provider, err := loadProvider(ctx, cfg, opts.Runtime)
	if err != nil {
		return err
	}
	system, user := prompt.PRSplitPrompt(base, changedFiles, diffForPrompt)
	resp, err := generateWithRetry(ctx, provider, model.Request{
		Task:         "pr-split",
		SystemPrompt: system,
		UserPrompt:   user,
	})
	if err != nil {
		return err
	}

	plan, err := parsePRSplitPlan(resp.Text, changedFiles)
	if err != nil {
		return err
	}
	printPRSplitPlan(plan)

	if !opts.Apply {
		fmt.Println(ui.Info("Run with --apply to materialize split branches."))
		return nil
	}

	clean, err := gitutil.IsWorkingTreeClean()
	if err != nil {
		return err
	}
	if !clean {
		return fmt.Errorf("pr-split --apply requires a clean working tree")
	}

	currentBranch, err := gitutil.CurrentBranch()
	if err != nil {
		return err
	}
	sourceRev, err := gitutil.ResolveRevision("HEAD")
	if err != nil {
		return err
	}

	defer func() {
		_ = gitutil.CheckoutExistingBranch(currentBranch)
	}()

	prefix := strings.TrimSpace(opts.Prefix)
	if prefix == "" {
		prefix = "split"
	}
	created := make([]string, 0, len(plan.Splits))

	for i, split := range plan.Splits {
		name := sanitizeBranchPart(split.Name)
		if name == "" {
			name = fmt.Sprintf("chunk-%02d", i+1)
		}
		branch := fmt.Sprintf("%s/%02d-%s", prefix, i+1, name)
		if err := gitutil.CheckoutBranch(branch, base, opts.Force); err != nil {
			return fmt.Errorf("create branch %s: %w", branch, err)
		}
		if err := gitutil.CheckoutFilesFrom(sourceRev, split.Files); err != nil {
			return fmt.Errorf("checkout files for %s: %w", branch, err)
		}
		if err := gitutil.StageFiles(split.Files); err != nil {
			return fmt.Errorf("stage files for %s: %w", branch, err)
		}
		staged, err := gitutil.StagedDiff()
		if err != nil {
			return err
		}
		if strings.TrimSpace(staged) == "" {
			fmt.Printf("%s\n", ui.Warning(fmt.Sprintf("No staged changes for %s, skipping commit.", branch)))
			continue
		}

		msg := strings.TrimSpace(split.Message)
		if msg == "" {
			msg = "chore: split " + split.Name
		}
		if err := gitutil.CommitMessage(msg); err != nil {
			return fmt.Errorf("commit %s: %w", branch, err)
		}
		created = append(created, branch)
	}

	fmt.Println(ui.Success("Created split branches:"))
	for _, branch := range created {
		fmt.Printf("- %s\n", branch)
	}
	return nil
}

func parsePRSplitPlan(raw string, changedFiles []string) (*prSplitPlan, error) {
	allowed := make(map[string]bool, len(changedFiles))
	for _, file := range changedFiles {
		allowed[file] = true
	}

	tryParse := func(s string) (*prSplitPlan, error) {
		var plan prSplitPlan
		if err := json.Unmarshal([]byte(s), &plan); err != nil {
			return nil, err
		}
		return normalizePRSplitPlan(&plan, allowed)
	}

	trimmed := strings.TrimSpace(raw)
	if trimmed != "" {
		if plan, err := tryParse(trimmed); err == nil {
			return plan, nil
		}
	}

	start := strings.Index(trimmed, "{")
	end := strings.LastIndex(trimmed, "}")
	if start >= 0 && end > start {
		if plan, err := tryParse(trimmed[start : end+1]); err == nil {
			return plan, nil
		}
	}
	return nil, fmt.Errorf("pr-split response is not valid JSON plan")
}

func normalizePRSplitPlan(plan *prSplitPlan, allowed map[string]bool) (*prSplitPlan, error) {
	if plan == nil || len(plan.Splits) == 0 {
		return nil, fmt.Errorf("pr-split plan has no splits")
	}

	used := map[string]string{}
	normalized := make([]prSplitChunk, 0, len(plan.Splits))

	for idx, split := range plan.Splits {
		name := strings.TrimSpace(split.Name)
		if name == "" {
			name = fmt.Sprintf("chunk-%d", idx+1)
		}
		msg := strings.TrimSpace(split.Message)
		if msg == "" {
			msg = "chore: split " + name
		}
		rationale := strings.TrimSpace(split.Rationale)
		files := make([]string, 0, len(split.Files))
		seenLocal := map[string]bool{}
		for _, file := range split.Files {
			file = strings.TrimSpace(file)
			if file == "" || !allowed[file] || seenLocal[file] {
				continue
			}
			if owner, exists := used[file]; exists {
				return nil, fmt.Errorf("file %s appears in multiple splits (%s and %s)", file, owner, name)
			}
			seenLocal[file] = true
			used[file] = name
			files = append(files, file)
		}
		if len(files) == 0 {
			continue
		}
		sort.Strings(files)
		normalized = append(normalized, prSplitChunk{
			Name:      name,
			Message:   msg,
			Rationale: rationale,
			Files:     files,
		})
	}
	rest := make([]string, 0)
	for file := range allowed {
		if _, ok := used[file]; !ok {
			rest = append(rest, file)
		}
	}
	sort.Strings(rest)
	if len(rest) > 0 {
		normalized = append(normalized, prSplitChunk{
			Name:      "remaining-files",
			Message:   "chore: split remaining files",
			Rationale: "Files not assigned by model output.",
			Files:     rest,
		})
	}
	if len(normalized) == 0 {
		return nil, fmt.Errorf("pr-split plan contains no usable file groups")
	}
	plan.Splits = normalized
	plan.Summary = strings.TrimSpace(plan.Summary)
	return plan, nil
}

func printPRSplitPlan(plan *prSplitPlan) {
	if plan == nil {
		return
	}
	if plan.Summary != "" {
		fmt.Printf("%s %s\n", ui.Accent("PR split summary:"), plan.Summary)
	}
	fmt.Println(ui.Bold("Suggested split plan:"))
	for i, split := range plan.Splits {
		fmt.Printf("%d) %s\n", i+1, split.Name)
		fmt.Printf("   message: %s\n", split.Message)
		if split.Rationale != "" {
			fmt.Printf("   rationale: %s\n", split.Rationale)
		}
		for _, file := range split.Files {
			fmt.Printf("   - %s\n", file)
		}
	}
}

var branchSafeRe = regexp.MustCompile(`[^a-z0-9._-]+`)

func sanitizeBranchPart(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, " ", "-")
	s = branchSafeRe.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-./")
	return s
}
