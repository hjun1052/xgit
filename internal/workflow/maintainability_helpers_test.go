package workflow

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	cfgpkg "github.com/hjun1052/xgit/internal/config"
)

func TestAliasStackHelpers(t *testing.T) {
	t.Setenv("XGIT_ALIAS_STACK", "ship, review, ,deploy ")
	got := readAliasStack()
	want := []string{"ship", "review", "deploy"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected alias stack: got=%#v want=%#v", got, want)
	}
	if !containsString(got, "review") {
		t.Fatalf("expected containsString to find review")
	}
	if containsString(got, "missing") {
		t.Fatalf("did not expect containsString to find missing")
	}
}

func TestRunAliasEarlyErrors(t *testing.T) {
	cfg := cfgpkg.Default()
	cfg.Aliases = map[string][]string{}

	if err := RunAlias(cfg, "", nil); err == nil || !strings.Contains(err.Error(), "alias name is empty") {
		t.Fatalf("expected empty alias name error, got %v", err)
	}

	if err := RunAlias(cfg, "ship", nil); err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("expected not found error, got %v", err)
	}

	cfg.Aliases["ship"] = []string{"commit"}
	t.Setenv("XGIT_ALIAS_STACK", "ship")
	if err := RunAlias(cfg, "ship", nil); err == nil || !strings.Contains(err.Error(), "recursion detected") {
		t.Fatalf("expected recursion detection error, got %v", err)
	}

	t.Setenv("XGIT_ALIAS_STACK", "a,b,c,d,e,f,g,h")
	if err := RunAlias(cfg, "ship", nil); err == nil || !strings.Contains(err.Error(), "depth exceeded") {
		t.Fatalf("expected depth exceeded error, got %v", err)
	}
}

func TestRequestInputLineFromPipe(t *testing.T) {
	oldStdin := os.Stdin
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	os.Stdin = r
	t.Cleanup(func() {
		os.Stdin = oldStdin
		_ = r.Close()
	})

	if _, err := w.WriteString("yes\n"); err != nil {
		t.Fatalf("write stdin: %v", err)
	}
	_ = w.Close()

	var line string
	out := captureStdout(t, func() {
		got, err := requestInputLine("Apply? ")
		if err != nil {
			t.Fatalf("requestInputLine: %v", err)
		}
		line = got
	})

	if line != "yes" {
		t.Fatalf("expected line=yes, got %q", line)
	}
	if !strings.Contains(out, "Apply?") {
		t.Fatalf("expected prompt output, got %q", out)
	}
}

func TestRequestApplyApprovalNonInteractive(t *testing.T) {
	oldStdin := os.Stdin
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	os.Stdin = r
	t.Cleanup(func() {
		os.Stdin = oldStdin
		_ = r.Close()
	})
	_ = w.Close()

	var approved bool
	out := captureStdout(t, func() {
		ok, err := requestApplyApproval("Apply now? ")
		if err != nil {
			t.Fatalf("requestApplyApproval: %v", err)
		}
		approved = ok
	})
	if approved {
		t.Fatalf("expected approval=false for non-interactive input")
	}
	if !strings.Contains(out, "Non-interactive input detected") {
		t.Fatalf("expected non-interactive warning, got %q", out)
	}
}

func TestExecutionSummaryStateAndPrint(t *testing.T) {
	s := newExecutionSummary("merge")
	if s.Status != "success" {
		t.Fatalf("expected initial status=success, got %q", s.Status)
	}

	s.addWarning("first warning")
	s.addSkipped("skip note")
	if s.Status != "partial" {
		t.Fatalf("expected partial status after warning/skip, got %q", s.Status)
	}

	s.markFailed(errors.New("boom"))
	if s.Status != "failed" || s.Fatal != "boom" {
		t.Fatalf("expected failed summary with fatal=boom, got status=%q fatal=%q", s.Status, s.Fatal)
	}

	out := captureStdout(t, s.print)
	if !strings.Contains(out, "Summary [merge]") || !strings.Contains(out, "boom") {
		t.Fatalf("expected summary output, got %q", out)
	}
}

func TestWarnPromptTruncationOutputsMessage(t *testing.T) {
	out := captureStderr(t, func() {
		warnPromptTruncation("diff", 100, 10)
	})
	if !strings.Contains(out, "diff was truncated for prompt budget") {
		t.Fatalf("expected truncation warning, got %q", out)
	}
}

func TestRunSyncWritesReportAndEnvExample(t *testing.T) {
	oldwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	tmp := t.TempDir()
	if err := os.Chdir(tmp); err != nil {
		t.Fatalf("chdir: %v", err)
	}
	t.Cleanup(func() { _ = os.Chdir(oldwd) })

	out := captureStdout(t, func() {
		if err := RunSync(context.Background(), cfgpkg.Default(), SyncOptions{
			WriteReport: true,
			Fix:         true,
		}); err != nil {
			t.Fatalf("RunSync: %v", err)
		}
	})
	if !strings.Contains(out, "Wrote .xgit/sync-report.md") {
		t.Fatalf("expected report write output, got %q", out)
	}
	if !strings.Contains(out, "Generated .env.example template") {
		t.Fatalf("expected env template output, got %q", out)
	}

	if _, err := os.Stat(filepath.Join(tmp, ".xgit", "sync-report.md")); err != nil {
		t.Fatalf("expected sync report file: %v", err)
	}
	if _, err := os.Stat(filepath.Join(tmp, ".env.example")); err != nil {
		t.Fatalf("expected .env.example file: %v", err)
	}
}

func TestBuildSyncReportDetectsGoManifest(t *testing.T) {
	oldwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	tmp := t.TempDir()
	if err := os.Chdir(tmp); err != nil {
		t.Fatalf("chdir: %v", err)
	}
	t.Cleanup(func() { _ = os.Chdir(oldwd) })

	if err := os.WriteFile("go.mod", []byte("module demo\n\ngo 1.22\n"), 0o644); err != nil {
		t.Fatalf("write go.mod: %v", err)
	}

	report := buildSyncReport()
	if !strings.Contains(report, "go.mod (Go)") {
		t.Fatalf("expected Go manifest hint in report, got %q", report)
	}
	if !strings.Contains(report, "Tool availability:") {
		t.Fatalf("expected tool availability section in report")
	}
}

func TestWriteEnvExampleIsIdempotent(t *testing.T) {
	oldwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	tmp := t.TempDir()
	if err := os.Chdir(tmp); err != nil {
		t.Fatalf("chdir: %v", err)
	}
	t.Cleanup(func() { _ = os.Chdir(oldwd) })

	if err := writeEnvExample(); err != nil {
		t.Fatalf("first writeEnvExample: %v", err)
	}
	custom := "CUSTOM=1\n"
	if err := os.WriteFile(".env.example", []byte(custom), 0o644); err != nil {
		t.Fatalf("overwrite .env.example: %v", err)
	}
	if err := writeEnvExample(); err != nil {
		t.Fatalf("second writeEnvExample: %v", err)
	}
	got, err := os.ReadFile(".env.example")
	if err != nil {
		t.Fatalf("read .env.example: %v", err)
	}
	if string(got) != custom {
		t.Fatalf("expected existing .env.example to remain unchanged, got %q", string(got))
	}
}

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("stdout pipe: %v", err)
	}
	os.Stdout = w
	defer func() { os.Stdout = old }()

	done := make(chan string, 1)
	go func() {
		var buf bytes.Buffer
		_, _ = io.Copy(&buf, r)
		done <- buf.String()
	}()

	fn()
	_ = w.Close()
	out := <-done
	_ = r.Close()
	return out
}

func captureStderr(t *testing.T, fn func()) string {
	t.Helper()
	old := os.Stderr
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("stderr pipe: %v", err)
	}
	os.Stderr = w
	defer func() { os.Stderr = old }()

	done := make(chan string, 1)
	go func() {
		var buf bytes.Buffer
		_, _ = io.Copy(&buf, r)
		done <- buf.String()
	}()

	fn()
	_ = w.Close()
	out := <-done
	_ = r.Close()
	return out
}
