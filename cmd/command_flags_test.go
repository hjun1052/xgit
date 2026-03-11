package cmd

import "testing"

func TestCommandFlagDefaults(t *testing.T) {
	t.Run("auto defaults", func(t *testing.T) {
		c := newAutoCommand()
		if got, _ := c.Flags().GetString("base"); got != "main" {
			t.Fatalf("expected auto --base default main, got %q", got)
		}
		if got, _ := c.Flags().GetBool("aggressive"); got {
			t.Fatalf("expected auto --aggressive default false")
		}
	})

	t.Run("merge defaults", func(t *testing.T) {
		c := newMergeCommand()
		if got, _ := c.Flags().GetString("direction"); got != "balanced" {
			t.Fatalf("expected merge --direction default balanced, got %q", got)
		}
		if got, _ := c.Flags().GetString("format"); got != "md" {
			t.Fatalf("expected merge --format default md, got %q", got)
		}
	})

	t.Run("rebase defaults", func(t *testing.T) {
		c := newRebaseCommand()
		if got, _ := c.Flags().GetBool("auto-resolve"); !got {
			t.Fatalf("expected rebase --auto-resolve default true")
		}
		if got, _ := c.Flags().GetBool("auto-apply"); got {
			t.Fatalf("expected rebase --auto-apply default false")
		}
	})

	t.Run("safe-refactor defaults", func(t *testing.T) {
		c := newSafeRefactorCommand()
		if got, _ := c.Flags().GetString("base"); got != "main" {
			t.Fatalf("expected safe-refactor --base default main, got %q", got)
		}
		if got, _ := c.Flags().GetString("focus"); got != "structure" {
			t.Fatalf("expected safe-refactor --focus default structure, got %q", got)
		}
	})

	t.Run("pr-split defaults", func(t *testing.T) {
		c := newPRSplitCommand()
		if got, _ := c.Flags().GetString("prefix"); got != "split" {
			t.Fatalf("expected pr-split --prefix default split, got %q", got)
		}
		if got, _ := c.Flags().GetBool("apply"); got {
			t.Fatalf("expected pr-split --apply default false")
		}
	})

	t.Run("sync defaults", func(t *testing.T) {
		c := newSyncCommand()
		if got, _ := c.Flags().GetBool("write-report"); !got {
			t.Fatalf("expected sync --write-report default true")
		}
		if got, _ := c.Flags().GetBool("fix"); got {
			t.Fatalf("expected sync --fix default false")
		}
	})

	t.Run("test-fix defaults", func(t *testing.T) {
		c := newTestFixCommand()
		if got, _ := c.Flags().GetBool("auto-apply"); got {
			t.Fatalf("expected test-fix --auto-apply default false")
		}
	})

	t.Run("doc defaults", func(t *testing.T) {
		c := newDocCommand()
		if got, _ := c.Flags().GetString("path"); got != "README.md" {
			t.Fatalf("expected doc --path default README.md, got %q", got)
		}
	})

	t.Run("deadcode defaults", func(t *testing.T) {
		c := newDeadcodeCommand()
		if got, _ := c.Flags().GetInt("max"); got != 100 {
			t.Fatalf("expected deadcode --max default 100, got %d", got)
		}
	})

	t.Run("hist-debug defaults", func(t *testing.T) {
		c := newHistDebugCommand()
		if got, _ := c.Flags().GetString("format"); got != "md" {
			t.Fatalf("expected hist-debug --format default md, got %q", got)
		}
		if got, _ := c.Flags().GetInt("flaky-retries"); got != 3 {
			t.Fatalf("expected hist-debug --flaky-retries default 3, got %d", got)
		}
	})

	t.Run("compare defaults", func(t *testing.T) {
		c := newCompareCommand()
		if got, _ := c.Flags().GetString("format"); got != "md" {
			t.Fatalf("expected compare --format default md, got %q", got)
		}
		if got, _ := c.Flags().GetStringArray("path"); len(got) != 0 {
			t.Fatalf("expected compare --path default empty, got %v", got)
		}
	})

	t.Run("update defaults", func(t *testing.T) {
		c := newUpdateCommand()
		if got, _ := c.Flags().GetString("repo"); got != "hjun1052/xgit" {
			t.Fatalf("expected update --repo default hjun1052/xgit, got %q", got)
		}
		if got, _ := c.Flags().GetString("version"); got != "latest" {
			t.Fatalf("expected update --version default latest, got %q", got)
		}
		if got, _ := c.Flags().GetBool("check"); got {
			t.Fatalf("expected update --check default false")
		}
		if got, _ := c.Flags().GetBool("yes"); got {
			t.Fatalf("expected update --yes default false")
		}
	})
}
