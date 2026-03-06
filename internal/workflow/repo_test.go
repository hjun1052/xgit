package workflow

import (
	"context"
	"strings"
	"testing"

	cfgpkg "github.com/hjun1052/xgit/internal/config"
)

func TestValidateRepoPrefix(t *testing.T) {
	tests := []struct {
		in      string
		want    string
		wantErr bool
	}{
		{in: "vendor/other", want: "vendor/other"},
		{in: " vendor/other/ ", want: "vendor/other"},
		{in: "vendor\\other", want: "vendor/other"},
		{in: "", wantErr: true},
		{in: "/", wantErr: true},
		{in: "../outside", wantErr: true},
		{in: "a/../../outside", wantErr: true},
	}

	for _, tc := range tests {
		got, err := validateRepoPrefix(tc.in)
		if tc.wantErr {
			if err == nil {
				t.Fatalf("validateRepoPrefix(%q): expected error", tc.in)
			}
			continue
		}
		if err != nil {
			t.Fatalf("validateRepoPrefix(%q): %v", tc.in, err)
		}
		if got != tc.want {
			t.Fatalf("validateRepoPrefix(%q): got %q want %q", tc.in, got, tc.want)
		}
	}
}

func TestRunRepoMergeAndSeparateOptionValidation(t *testing.T) {
	cfg := cfgpkg.Default()

	if err := RunRepoMerge(context.Background(), cfg, RepoMergeOptions{
		RepoURL: "",
		Prefix:  "vendor/other",
	}); err == nil || !strings.Contains(err.Error(), "repo url/path is required") {
		t.Fatalf("expected repo url validation error, got %v", err)
	}

	if err := RunRepoMerge(context.Background(), cfg, RepoMergeOptions{
		RepoURL: "https://example.com/repo.git",
		Prefix:  "../oops",
	}); err == nil || !strings.Contains(err.Error(), "invalid prefix") {
		t.Fatalf("expected prefix validation error, got %v", err)
	}

	if err := RunRepoSeparate(context.Background(), cfg, RepoSeparateOptions{
		Prefix: "",
	}); err == nil || !strings.Contains(err.Error(), "prefix is required") {
		t.Fatalf("expected empty prefix validation error, got %v", err)
	}
}
