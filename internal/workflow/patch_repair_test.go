package workflow

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hjun1052/xgit/internal/model"
)

type staticProvider struct {
	text string
}

func (p staticProvider) Name() string { return "static" }

func (p staticProvider) Generate(_ context.Context, _ model.Request) (model.Response, error) {
	return model.Response{Text: p.text}, nil
}

func TestPreparePatchForApplyRepairsMalformedPatch(t *testing.T) {
	repo := t.TempDir()
	oldwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	if err := os.Chdir(repo); err != nil {
		t.Fatalf("chdir: %v", err)
	}
	t.Cleanup(func() { _ = os.Chdir(oldwd) })
	runGitCmd(t, repo, "init")
	runGitCmd(t, repo, "config", "user.email", "test@example.com")
	runGitCmd(t, repo, "config", "user.name", "Test")

	path := filepath.Join(repo, "a.txt")
	if err := os.WriteFile(path, []byte("hello\n"), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
	runGitCmd(t, repo, "add", "a.txt")
	runGitCmd(t, repo, "commit", "-m", "init")

	rawOutput := "@@ -1 +1 @@\n-HELLO\n+hi\n"
	repair := `diff --git a/a.txt b/a.txt
--- a/a.txt
+++ b/a.txt
@@ -1 +1 @@
-hello
+hi
`

	patchText, repaired, err := preparePatchForApply(context.Background(), staticProvider{text: repair}, rawOutput, []string{"a.txt"})
	if err != nil {
		t.Fatalf("expected repair success, got err: %v", err)
	}
	if !repaired {
		t.Fatalf("expected repaired=true")
	}
	if patchText == "" {
		t.Fatalf("expected non-empty patch text")
	}
}

func runGitCmd(t *testing.T, repo string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = repo
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v failed: %v\n%s", args, err, string(out))
	}
}

func TestValidatePatchSizeLimit(t *testing.T) {
	t.Setenv("XGIT_MAX_PATCH_BYTES", "20")
	if err := validatePatchSize(strings.Repeat("a", 20)); err != nil {
		t.Fatalf("expected limit edge to pass, got %v", err)
	}
	if err := validatePatchSize(strings.Repeat("a", 21)); err == nil {
		t.Fatalf("expected oversize patch error")
	}
}

func TestPreparePatchForApplyRejectsOversizePatch(t *testing.T) {
	t.Setenv("XGIT_MAX_PATCH_BYTES", "30")
	raw := `diff --git a/a.txt b/a.txt
--- a/a.txt
+++ b/a.txt
@@ -1 +1 @@
-a
+b
`
	_, _, err := preparePatchForApply(context.Background(), nil, raw, []string{"a.txt"})
	if err == nil || !strings.Contains(err.Error(), "patch too large") {
		t.Fatalf("expected patch size rejection, got %v", err)
	}
}
