package workflow

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	cfgpkg "github.com/hjun1052/xgit/internal/config"
	"github.com/hjun1052/xgit/internal/gitutil"
	"github.com/hjun1052/xgit/internal/model"
	"github.com/hjun1052/xgit/internal/prompt"
	"github.com/hjun1052/xgit/internal/ui"
	"github.com/hjun1052/xgit/internal/validation"
)

type TestFixOptions struct {
	TestCmd   string
	AutoApply bool
	Runtime   RuntimeOptions
}

type DocOptions struct {
	WriteToFile bool
	Path        string
	Runtime     RuntimeOptions
}

func RunTestFix(ctx context.Context, cfg *cfgpkg.Config, opts TestFixOptions) error {
	if err := gitutil.EnsureRepository(); err != nil {
		return err
	}
	testCmd := strings.TrimSpace(opts.TestCmd)
	if testCmd == "" {
		testCmd = strings.TrimSpace(cfg.TestCommand)
	}
	if testCmd == "" {
		testCmd = validation.DetectTestCommand()
	}
	if testCmd == "" {
		return fmt.Errorf("no test command found; pass --test or set xgit config set test-command")
	}

	stopSpinner := startSpinner(fmt.Sprintf("Running tests (%s)", testCmd))
	failureLog, err := validation.RunCaptureWithOptions(testCmd, cfg.AllowShellCommands)
	stopSpinner()
	if err == nil {
		fmt.Println(ui.Success("Tests already passing. No fix required."))
		if strings.TrimSpace(failureLog) != "" {
			fmt.Print(failureLog)
		}
		return nil
	}
	if errors.Is(err, validation.ErrShellExecutionRequired) || errors.Is(err, validation.ErrInvalidCommand) {
		return err
	}

	provider, err := loadProvider(ctx, cfg, opts.Runtime)
	if err != nil {
		return err
	}
	recent, _ := gitutil.RecentCommits(10)
	failureForPrompt, failureTruncated := truncateForPrompt(failureLog, maxFailureLogChars)
	if failureTruncated {
		warnPromptTruncation("test failure log", len(failureLog), maxFailureLogChars)
	}
	recentForPrompt, recentTruncated := truncateForPrompt(recent, maxRecentCommitChars)
	if recentTruncated {
		warnPromptTruncation("recent commits", len(recent), maxRecentCommitChars)
	}
	system, user := prompt.TestFixPrompt(testCmd, failureForPrompt, recentForPrompt)
	resp, err := generateWithRetry(ctx, provider, model.Request{
		Task:         "test-fix",
		SystemPrompt: system,
		UserPrompt:   user,
	})
	if err != nil {
		return err
	}

	patchText, repaired, err := preparePatchForApply(ctx, provider, resp.Text, nil)
	if repaired {
		fmt.Println(ui.Warning("[warning] test-fix patch format was repaired automatically."))
	}
	if err != nil {
		return err
	}
	if strings.TrimSpace(patchText) == "" {
		fmt.Println(resp.Text)
		return fmt.Errorf("test-fix did not return unified diff patch")
	}

	if !opts.AutoApply && cfg.ApprovalMode != "auto" {
		fmt.Println(ui.Accent("Generated test-fix patch:"))
		fmt.Println()
		fmt.Println(patchText)
		ok, err := requestApplyApproval("Apply this patch now? [y/N]: ")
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

	fmt.Printf("%s\n", ui.Accent(fmt.Sprintf("Re-running tests: %s", testCmd)))
	stopSpinner = startSpinner(fmt.Sprintf("Re-running tests (%s)", testCmd))
	postLog, postErr := validation.RunCaptureWithOptions(testCmd, cfg.AllowShellCommands)
	stopSpinner()
	if strings.TrimSpace(postLog) != "" {
		fmt.Print(postLog)
	}
	if postErr != nil {
		return postErr
	}
	fmt.Println(ui.Success("test-fix applied and tests are now passing."))
	return nil
}

func RunDoc(ctx context.Context, cfg *cfgpkg.Config, opts DocOptions) error {
	if err := gitutil.EnsureRepository(); err != nil {
		return err
	}
	provider, err := loadProvider(ctx, cfg, opts.Runtime)
	if err != nil {
		return err
	}
	files, err := gitutil.TrackedFiles()
	if err != nil {
		return err
	}
	if len(files) > 200 {
		files = files[:200]
	}
	recent, _ := gitutil.RecentCommits(20)
	system, user := prompt.DocPrompt(files, recent)
	resp, err := generateWithRetry(ctx, provider, model.Request{
		Task:         "doc",
		SystemPrompt: system,
		UserPrompt:   user,
	})
	if err != nil {
		return err
	}
	doc := strings.TrimSpace(resp.Text)
	if !opts.WriteToFile {
		fmt.Println(doc)
		return nil
	}
	path := strings.TrimSpace(opts.Path)
	if path == "" {
		path = "README.md"
	}
	if cfg.ApprovalMode != "auto" {
		ok, err := requestApplyApproval(fmt.Sprintf("Write generated documentation to %s? [y/N]: ", path))
		if err != nil {
			return err
		}
		if !ok {
			fmt.Println(ui.Warning("Skipped writing documentation."))
			return nil
		}
	}
	if err := os.WriteFile(path, []byte(doc+"\n"), 0o644); err != nil {
		return err
	}
	fmt.Printf("%s\n", ui.Success(fmt.Sprintf("Documentation written to %s", path)))
	return nil
}
