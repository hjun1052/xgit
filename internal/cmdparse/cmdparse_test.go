package cmdparse

import (
	"reflect"
	"testing"
)

func TestParseWords(t *testing.T) {
	got, err := ParseWords(`go test "./pkg/..."`)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	want := []string{"go", "test", "./pkg/..."}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("parse mismatch: got=%v want=%v", got, want)
	}
}

func TestParseWordsErrors(t *testing.T) {
	if _, err := ParseWords(`echo "unterminated`); err == nil {
		t.Fatalf("expected parse error")
	}
}

func TestHasShellOperators(t *testing.T) {
	if !HasShellOperators([]string{"echo", "ok", "&&", "exit", "1"}) {
		t.Fatalf("expected shell operator detection")
	}
	if HasShellOperators([]string{"go", "test", "./..."}) {
		t.Fatalf("did not expect shell operator detection")
	}
}
