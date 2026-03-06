package workflow

import (
	"strings"
	"testing"
)

func TestExtractMergeRationale_WithExplanationAndDiff(t *testing.T) {
	raw := `Rationale:
- Keep left branch API
- Preserve existing call sites

diff --git a/a.go b/a.go
--- a/a.go
+++ b/a.go
@@ -1 +1 @@
-old
+new
`
	got := extractMergeRationale(raw)
	if !strings.Contains(got, "Keep left branch API") {
		t.Fatalf("expected rationale to include bullet, got: %q", got)
	}
}

func TestExtractMergeRationale_DiffOnly(t *testing.T) {
	raw := `diff --git a/a.go b/a.go
--- a/a.go
+++ b/a.go
@@ -1 +1 @@
-old
+new
`
	got := extractMergeRationale(raw)
	if got != "" {
		t.Fatalf("expected empty rationale, got: %q", got)
	}
}
