package cmd

import (
	"strings"
	"testing"

	cfgpkg "github.com/hjun1052/xgit/internal/config"
)

func TestAliasSetListRemoveCommands(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	if _, err := execRoot("alias", "set", "ship", "review --base main", "commit --apply"); err != nil {
		t.Fatalf("alias set via args failed: %v", err)
	}

	cfg, err := cfgpkg.Load()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	steps := cfg.Aliases["ship"]
	if len(steps) != 2 || steps[0] != "review --base main" || steps[1] != "commit --apply" {
		t.Fatalf("unexpected alias steps after set: %#v", steps)
	}

	out := mustExecRoot(t, "alias", "list")
	if !strings.Contains(out, "- ship:") || !strings.Contains(out, "1) review --base main") {
		t.Fatalf("unexpected alias list output: %q", out)
	}

	if _, err := execRoot("alias", "remove", "ship"); err != nil {
		t.Fatalf("alias remove failed: %v", err)
	}
	out = mustExecRoot(t, "alias", "list")
	if !strings.Contains(out, "No aliases configured.") {
		t.Fatalf("expected empty alias list output, got: %q", out)
	}
}

func TestAliasSetCommandValidation(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	if _, err := execRoot("alias", "set", "ship"); err == nil || !strings.Contains(err.Error(), "at least one step") {
		t.Fatalf("expected missing-step validation error, got %v", err)
	}
	if _, err := execRoot("alias", "set", "deadcode", "review"); err == nil || !strings.Contains(err.Error(), "reserved command name") {
		t.Fatalf("expected reserved-name validation error, got %v", err)
	}
	if _, err := execRoot("alias", "set", "bad name", "review"); err == nil || !strings.Contains(err.Error(), "invalid character") {
		t.Fatalf("expected invalid-name validation error, got %v", err)
	}
}
