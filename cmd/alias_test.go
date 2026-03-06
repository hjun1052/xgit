package cmd

import (
	"reflect"
	"testing"
)

func TestNormalizeAliasSteps(t *testing.T) {
	t.Run("prefers flag steps when provided", func(t *testing.T) {
		got := normalizeAliasSteps(
			[]string{" review --base main ", "   ", "commit --apply"},
			[]string{"ignored"},
		)
		want := []string{"review --base main", "commit --apply"}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("unexpected normalized steps: got=%#v want=%#v", got, want)
		}
	})

	t.Run("falls back to arg steps", func(t *testing.T) {
		got := normalizeAliasSteps(nil, []string{" enhance --focus readability ", ""})
		want := []string{"enhance --focus readability"}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("unexpected normalized steps: got=%#v want=%#v", got, want)
		}
	})
}

func TestValidateAliasName(t *testing.T) {
	valid := []string{"ship", "ship_fast", "ship-fast", "r2d2"}
	for _, name := range valid {
		if err := validateAliasName(name); err != nil {
			t.Fatalf("expected %q to be valid, got error: %v", name, err)
		}
	}

	invalid := []string{"", "bad name", "bad/name", "bad.name", "deadcode"}
	for _, name := range invalid {
		if err := validateAliasName(name); err == nil {
			t.Fatalf("expected %q to be invalid", name)
		}
	}
}
