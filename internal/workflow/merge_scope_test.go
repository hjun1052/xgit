package workflow

import (
	"reflect"
	"testing"
)

func TestEvaluateMergePatchScopeWithinBounds(t *testing.T) {
	patchText := `diff --git a/a.go b/a.go
--- a/a.go
+++ b/a.go
@@ -1 +1 @@
-old
+new
`

	got := evaluateMergePatchScope(patchText, []string{"a.go"})

	if !reflect.DeepEqual(got.PatchFiles, []string{"a.go"}) {
		t.Fatalf("unexpected patch files: %#v", got.PatchFiles)
	}
	if len(got.OutOfScopeFiles) != 0 {
		t.Fatalf("expected no out-of-scope files, got %#v", got.OutOfScopeFiles)
	}
}

func TestEvaluateMergePatchScopeDetectsOutOfScope(t *testing.T) {
	patchText := `diff --git a/a.go b/a.go
--- a/a.go
+++ b/a.go
@@ -1 +1 @@
-old
+new
diff --git a/extra.txt b/extra.txt
new file mode 100644
index 0000000..1111111
--- /dev/null
+++ b/extra.txt
@@ -0,0 +1 @@
+x
`

	got := evaluateMergePatchScope(patchText, []string{"a.go"})

	if !reflect.DeepEqual(got.PatchFiles, []string{"a.go", "extra.txt"}) {
		t.Fatalf("unexpected patch files: %#v", got.PatchFiles)
	}
	if !reflect.DeepEqual(got.OutOfScopeFiles, []string{"extra.txt"}) {
		t.Fatalf("unexpected out-of-scope files: %#v", got.OutOfScopeFiles)
	}
}
