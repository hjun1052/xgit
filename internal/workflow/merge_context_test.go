package workflow

import (
	"slices"
	"testing"
)

func TestSelectRelatedFiles(t *testing.T) {
	conflicts := []string{"pkg/service/user.go"}
	tracked := []string{
		"pkg/service/user.go",
		"pkg/service/user_test.go",
		"pkg/service/order.go",
		"pkg/repo/user_repo.go",
		"README.md",
	}
	got := selectRelatedFiles(conflicts, tracked, 3)
	if len(got) == 0 {
		t.Fatalf("expected related files")
	}
	if !slices.Contains(got, "pkg/service/user_test.go") {
		t.Fatalf("expected user_test.go in related files, got %v", got)
	}
}
