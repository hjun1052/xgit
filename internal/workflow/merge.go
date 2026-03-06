package workflow

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	cfgpkg "github.com/hjun1052/xgit/internal/config"
	"github.com/hjun1052/xgit/internal/gitutil"
	"github.com/hjun1052/xgit/internal/model"
	"github.com/hjun1052/xgit/internal/patch"
	"github.com/hjun1052/xgit/internal/prompt"
	"github.com/hjun1052/xgit/internal/ui"
)

type MergeOptions struct {
	AutoApply       bool
	Format          string
	Direction       string
	Guidance        string
	AllowOutOfScope bool
	Runtime         RuntimeOptions
}

type mergeReport struct {
	Status              string   `json:"status"`
	Provider            string   `json:"provider,omitempty"`
	Direction           string   `json:"direction,omitempty"`
	Guidance            string   `json:"guidance,omitempty"`
	AllowOutOfScope     bool     `json:"allow_out_of_scope"`
	PatchFiles          []string `json:"patch_files,omitempty"`
	OutOfScopeFiles     []string `json:"out_of_scope_files,omitempty"`
	ConflictFiles       []string `json:"conflict_files,omitempty"`
	AutoResolvableFiles []string `json:"auto_resolvable_files,omitempty"`
	ResolvedFiles       []string `json:"resolved_files,omitempty"`
	RemainingConflicts  []string `json:"remaining_conflicts,omitempty"`
	Skipped             []string `json:"skipped,omitempty"`
	Warnings            []string `json:"warnings,omitempty"`
	Rationale           string   `json:"rationale,omitempty"`
	Patch               string   `json:"patch,omitempty"`
	PatchDetected       bool     `json:"patch_detected"`
	PatchApplied        bool     `json:"patch_applied"`
	Error               string   `json:"error,omitempty"`
}

func RunMerge(ctx context.Context, cfg *cfgpkg.Config, opts MergeOptions) (err error) {
	format := strings.TrimSpace(opts.Format)
	if format == "" {
		format = "md"
	}
	if format != "md" && format != "json" {
		return fmt.Errorf("format must be md or json")
	}
	direction := strings.ToLower(strings.TrimSpace(opts.Direction))
	if direction == "" {
		direction = "balanced"
	}
	if direction != "balanced" && direction != "ours" && direction != "theirs" {
		return fmt.Errorf("direction must be one of balanced|ours|theirs")
	}
	guidance := strings.TrimSpace(opts.Guidance)

	summary := newExecutionSummary("merge")
	defer func() {
		if err != nil {
			summary.markFailed(err)
		}
		if format != "json" {
			summary.print()
		}
	}()

	if err := gitutil.EnsureRepository(); err != nil {
		return err
	}
	files, err := gitutil.ConflictedFiles()
	if err != nil {
		return err
	}
	if len(files) == 0 {
		return fmt.Errorf("no merge conflicts detected (run `git merge <branch>` first, then run `xgit merge` while conflicts are unresolved)")
	}
	progressf("Detected %d conflicted file(s).", len(files))

	statuses, err := gitutil.ConflictStatuses()
	if err != nil {
		summary.addWarning(fmt.Sprintf("could not read detailed conflict statuses: %v", err))
		statuses = map[string]string{}
	}

	var resolvable []string
	for _, file := range files {
		status := statuses[file]
		if status == "" {
			summary.addSkipped(fmt.Sprintf("%s conflict status could not be determined. Resolve manually.", file))
			continue
		}
		if !gitutil.IsAutoResolvableConflictStatus(status) {
			summary.addSkipped(gitutil.ConflictHandoffHint(file, status))
			continue
		}
		if gitutil.IsSubmodulePath(file) {
			summary.addSkipped(fmt.Sprintf("%s is a submodule conflict. Resolve manually.", file))
			continue
		}
		if gitutil.IsSymlinkPath(file) {
			summary.addSkipped(fmt.Sprintf("%s is a symbolic link conflict. Resolve manually.", file))
			continue
		}
		if gitutil.IsLikelyBinaryFile(file) {
			summary.addSkipped(fmt.Sprintf("%s looks binary. Resolve manually.", file))
			continue
		}
		resolvable = append(resolvable, file)
	}
	sort.Strings(resolvable)
	if len(resolvable) == 0 {
		return fmt.Errorf("no auto-resolvable text conflicts found")
	}
	progressf("Auto-resolvable text conflicts: %d", len(resolvable))

	conflicts := make(map[string]string, len(resolvable))
	var readable []string
	for _, file := range resolvable {
		content, readErr := gitutil.ReadFile(file)
		if readErr != nil {
			summary.addSkipped(fmt.Sprintf("%s could not be read (%v). Resolve manually.", file, readErr))
			continue
		}
		conflicts[file] = content
		readable = append(readable, file)
	}
	if len(readable) == 0 {
		return fmt.Errorf("no readable auto-resolvable text conflicts found")
	}
	progressf("Collected conflict context for %d file(s).", len(readable))
	related := buildMergeRelatedContext(readable, 8)
	recent, _ := gitutil.RecentCommits(12)

	provider, err := loadProvider(ctx, cfg, opts.Runtime)
	if err != nil {
		return err
	}
	progressf("Requesting AI merge resolution with provider=%s...", provider.Name())
	if guidance != "" || direction != "balanced" {
		progressf("Applying merge guidance direction=%s", direction)
	}
	system, user := prompt.MergePrompt(conflicts, related, recent, direction, guidance)
	resp, err := generateWithRetry(ctx, provider, model.Request{
		Task:         "merge-resolution",
		SystemPrompt: system,
		UserPrompt:   user,
	})
	if err != nil {
		return err
	}

	rationale := extractMergeRationale(resp.Text)
	if format == "md" && strings.TrimSpace(rationale) != "" {
		fmt.Println(ui.Accent("Merge rationale:"))
		fmt.Println(rationale)
		fmt.Println()
	}

	progressf("AI response received. Validating patch...")

	patchText, repaired, err := preparePatchForApply(ctx, provider, resp.Text, readable)
	if repaired {
		summary.addWarning("model patch format was repaired automatically")
	}
	if err != nil {
		return err
	}
	if strings.TrimSpace(patchText) == "" {
		fmt.Println(resp.Text)
		return fmt.Errorf("model output did not contain unified diff")
	}

	report := mergeReport{
		Status:              summary.Status,
		Provider:            provider.Name(),
		Direction:           direction,
		Guidance:            guidance,
		AllowOutOfScope:     opts.AllowOutOfScope,
		ConflictFiles:       append([]string(nil), files...),
		AutoResolvableFiles: append([]string(nil), readable...),
		Skipped:             append([]string(nil), summary.Skipped...),
		Warnings:            append([]string(nil), summary.Warnings...),
		Rationale:           strings.TrimSpace(rationale),
		Patch:               patchText,
		PatchDetected:       true,
	}

	scopeCheck := evaluateMergePatchScope(patchText, readable)
	patchFiles := scopeCheck.PatchFiles
	outOfScope := scopeCheck.OutOfScopeFiles
	report.PatchFiles = append([]string(nil), patchFiles...)
	report.OutOfScopeFiles = append([]string(nil), outOfScope...)
	if len(outOfScope) > 0 {
		sort.Strings(outOfScope)
		if format != "json" && !opts.AllowOutOfScope {
			return fmt.Errorf("merge patch touches out-of-scope files: %s (rerun with --allow-out-of-scope if intentional)", strings.Join(outOfScope, ", "))
		}
		summary.addWarning(fmt.Sprintf("merge patch touched out-of-scope files: %s", strings.Join(outOfScope, ", ")))
	}
	report.Warnings = append([]string(nil), summary.Warnings...)
	report.Status = summary.Status
	if format == "json" {
		return printMergeJSON(report)
	}

	if !opts.AutoApply && cfg.ApprovalMode != "auto" {
		fmt.Println(ui.Accent("Generated patch (preview):"))
		fmt.Println()
		fmt.Println(patchText)
		ok, err := requestApplyApproval("Patch check passed. Apply this patch now? [y/N]: ")
		if err != nil {
			return err
		}
		if !ok {
			fmt.Println(ui.Warning("Skipped patch apply."))
			return nil
		}
	}

	if err := gitutil.ApplyPatch3Way(patchText); err != nil {
		return err
	}
	progressf("Patch applied. Staging resolved files...")

	if err := gitutil.StageFiles(readable); err != nil {
		return fmt.Errorf("patch applied but failed to stage resolved files: %w", err)
	}

	remaining, err := gitutil.ConflictedFiles()
	if err != nil {
		return err
	}
	if len(remaining) > 0 {
		if len(summary.Skipped) == 0 {
			return fmt.Errorf("merge patch applied but conflicts remain unresolved: %s", strings.Join(remaining, ", "))
		}
		summary.addWarning(fmt.Sprintf("%d conflict(s) remain for manual resolution", len(remaining)))
		fmt.Printf("%s\n", ui.Warning(fmt.Sprintf("Partially resolved %d file(s). Remaining conflicts: %s", len(readable), strings.Join(remaining, ", "))))
		return nil
	}

	progressf("All merge conflicts resolved. Running validation...")
	if err := runValidationIfEnabled(cfg); err != nil {
		return err
	}

	fmt.Printf("%s\n", ui.Success(fmt.Sprintf("Patch applied successfully for %d file(s).", len(readable))))
	return nil
}

func printMergeJSON(v mergeReport) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(b))
	return nil
}

// mergePatchScope summarizes which files a generated merge patch touches and
// which ones exceed the allowed conflict set.
type mergePatchScope struct {
	PatchFiles      []string
	OutOfScopeFiles []string
}

// evaluateMergePatchScope compares patch targets against the list of
// auto-resolvable conflicted files to enforce merge patch boundaries.
func evaluateMergePatchScope(patchText string, allowedFiles []string) mergePatchScope {
	patchFiles := patch.TargetFiles(patchText)
	allowed := make(map[string]bool, len(allowedFiles))
	for _, file := range allowedFiles {
		allowed[file] = true
	}

	outOfScope := make([]string, 0)
	for _, target := range patchFiles {
		if !allowed[target] {
			outOfScope = append(outOfScope, target)
		}
	}
	sort.Strings(patchFiles)
	sort.Strings(outOfScope)
	return mergePatchScope{
		PatchFiles:      patchFiles,
		OutOfScopeFiles: outOfScope,
	}
}
