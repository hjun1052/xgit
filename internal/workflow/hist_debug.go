package workflow

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	cfgpkg "github.com/hjun1052/xgit/internal/config"
	"github.com/hjun1052/xgit/internal/gitutil"
	"github.com/hjun1052/xgit/internal/model"
	"github.com/hjun1052/xgit/internal/prompt"
	"github.com/hjun1052/xgit/internal/ui"
)

type HistDebugOptions struct {
	GoodRev      string
	BadRev       string
	TestCmd      string
	AutoApply    bool
	Format       string
	FlakyRetries int
	Runtime      RuntimeOptions
}

type histDebugReport struct {
	GoodRev          string   `json:"good_rev"`
	BadRev           string   `json:"bad_rev"`
	TestCommand      string   `json:"test_command"`
	FlakyRetries     int      `json:"flaky_retries"`
	FirstBadCommit   string   `json:"first_bad_commit,omitempty"`
	Ambiguous        bool     `json:"ambiguous"`
	CandidateCommits []string `json:"candidate_commits,omitempty"`
	SkipCount        int      `json:"skip_count"`
	AnalyzedCommit   string   `json:"analyzed_commit"`
	Analysis         string   `json:"analysis"`
	PatchDetected    bool     `json:"patch_detected"`
	PatchApplied     bool     `json:"patch_applied"`
	BisectLog        string   `json:"bisect_log,omitempty"`
}

func RunHistDebug(ctx context.Context, cfg *cfgpkg.Config, opts HistDebugOptions) (err error) {
	summary := newExecutionSummary("hist-debug")
	defer func() {
		if err != nil {
			summary.markFailed(err)
		}
		summary.print()
	}()

	if err := gitutil.EnsureRepository(); err != nil {
		return err
	}
	format := strings.TrimSpace(opts.Format)
	if format == "" {
		format = "md"
	}
	if format != "md" && format != "json" {
		return fmt.Errorf("format must be md or json")
	}

	if opts.FlakyRetries <= 0 {
		opts.FlakyRetries = 1
	}
	if !cfg.AllowShellCommands && opts.FlakyRetries > 1 {
		summary.addWarning("flaky-retries > 1 requires shell mode; falling back to flaky-retries=1")
		opts.FlakyRetries = 1
	}
	stopBisectSpinner := startSpinner("Running git bisect and tests")
	bisectResult, err := gitutil.BisectRunDetailed(opts.GoodRev, opts.BadRev, opts.TestCmd, gitutil.BisectOptions{
		FlakyRetries:       opts.FlakyRetries,
		AllowShellCommands: cfg.AllowShellCommands,
	})
	stopBisectSpinner()
	if err != nil {
		return err
	}
	if bisectResult.SkipCount > 0 {
		summary.addWarning(fmt.Sprintf("bisect skipped %d commit(s); result confidence may be reduced", bisectResult.SkipCount))
	}
	analyzedCommit := bisectResult.FirstBad
	if analyzedCommit == "" && len(bisectResult.CandidateCommits) > 0 {
		analyzedCommit = bisectResult.CandidateCommits[0]
		summary.addWarning(fmt.Sprintf("bisect ambiguous; analyzing first candidate %s", analyzedCommit))
	}
	if analyzedCommit == "" {
		return fmt.Errorf("could not determine a candidate commit to analyze")
	}

	commitPatch, err := gitutil.ShowCommit(analyzedCommit)
	if err != nil {
		return err
	}

	provider, err := loadProvider(ctx, cfg, opts.Runtime)
	if err != nil {
		return err
	}
	truncatedLog := truncate(bisectResult.Log, 12000)
	truncatedPatch := truncate(commitPatch, 30000)
	if len(strings.TrimSpace(bisectResult.Log)) > len(strings.TrimSpace(truncatedLog)) {
		summary.addWarning("bisect log was truncated for model context size limits")
	}
	if len(strings.TrimSpace(commitPatch)) > len(strings.TrimSpace(truncatedPatch)) {
		summary.addWarning("commit patch was truncated for model context size limits")
	}

	system, user := prompt.HistDebugPrompt(analyzedCommit, truncatedLog, truncatedPatch)
	resp, err := generateWithRetry(ctx, provider, model.Request{
		Task:         "hist-debug",
		SystemPrompt: system,
		UserPrompt:   user,
	})
	if err != nil {
		return err
	}

	output := strings.TrimSpace(resp.Text)
	suggestedPatch, repaired, patchErr := preparePatchForApply(ctx, provider, output, nil)
	if repaired {
		summary.addWarning("suggested patch format was repaired automatically")
	}
	if patchErr != nil {
		summary.addWarning(patchErr.Error())
		suggestedPatch = ""
	}
	report := histDebugReport{
		GoodRev:          opts.GoodRev,
		BadRev:           opts.BadRev,
		TestCommand:      opts.TestCmd,
		FlakyRetries:     opts.FlakyRetries,
		FirstBadCommit:   bisectResult.FirstBad,
		Ambiguous:        bisectResult.Ambiguous,
		CandidateCommits: bisectResult.CandidateCommits,
		SkipCount:        bisectResult.SkipCount,
		AnalyzedCommit:   analyzedCommit,
		Analysis:         output,
		PatchDetected:    strings.TrimSpace(suggestedPatch) != "",
		BisectLog:        bisectResult.Log,
	}

	if format == "md" {
		if bisectResult.Ambiguous {
			fmt.Printf("%s\n", ui.Warning(fmt.Sprintf("Bisect ambiguous. Candidate commits: %s", strings.Join(bisectResult.CandidateCommits, ", "))))
			fmt.Printf("%s\n\n", ui.Accent(fmt.Sprintf("Analyzing first candidate: %s", analyzedCommit)))
		} else {
			fmt.Printf("%s\n\n", ui.Accent(fmt.Sprintf("First bad commit: %s", analyzedCommit)))
		}
		fmt.Println(output)
	}

	if strings.TrimSpace(suggestedPatch) == "" {
		if format == "json" {
			return printJSON(report)
		}
		return nil
	}

	shouldApply := opts.AutoApply || cfg.ApprovalMode == "auto"
	if format == "json" && !shouldApply {
		return printJSON(report)
	}
	if !shouldApply {
		ok, err := requestApplyApproval("\nSuggested patch is valid. Apply now? [y/N]: ")
		if err != nil {
			return err
		}
		if !ok {
			fmt.Println(ui.Warning("Skipped patch apply."))
			if format == "json" {
				return printJSON(report)
			}
			return nil
		}
	}

	if err := gitutil.ApplyPatch3Way(suggestedPatch); err != nil {
		return err
	}
	if err := runValidationIfEnabled(cfg); err != nil {
		return err
	}
	report.PatchApplied = true
	if format == "json" {
		return printJSON(report)
	}
	fmt.Println(ui.Success("Hist-debug patch applied successfully."))
	return nil
}

func printJSON(v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(b))
	return nil
}
