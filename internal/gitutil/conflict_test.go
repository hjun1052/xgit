package gitutil

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseConflictStatusesPorcelain(t *testing.T) {
	out := `UU src/a.go
DU src/deleted.go
 M src/clean.go
?? new.file
UU "src/with space.go"
UU src/old name.go -> src/new name.go
`
	got := parseConflictStatusesPorcelain(out)

	if got["src/a.go"] != "UU" {
		t.Fatalf("expected UU for src/a.go, got %q", got["src/a.go"])
	}
	if got["src/deleted.go"] != "DU" {
		t.Fatalf("expected DU for src/deleted.go, got %q", got["src/deleted.go"])
	}
	if _, ok := got["src/clean.go"]; ok {
		t.Fatalf("did not expect non-conflict entry")
	}
	if got["src/with space.go"] != "UU" {
		t.Fatalf("expected quoted path to be unquoted, got %q", got["src/with space.go"])
	}
	if got["src/new name.go"] != "UU" {
		t.Fatalf("expected rename destination path, got %q", got["src/new name.go"])
	}
}

func TestIsAutoResolvableConflictStatus(t *testing.T) {
	if !IsAutoResolvableConflictStatus("UU") {
		t.Fatalf("expected UU to be auto-resolvable")
	}
	for _, status := range []string{"DU", "UD", "AA", "AU", "UA", "DD", ""} {
		if IsAutoResolvableConflictStatus(status) {
			t.Fatalf("expected %q to require manual resolution", status)
		}
	}
}

func TestConflictHandoffHint(t *testing.T) {
	hint := ConflictHandoffHint("a.go", "DU")
	if !strings.Contains(hint, "deleted") {
		t.Fatalf("unexpected hint: %s", hint)
	}
}

func TestIsLikelyBinaryFile(t *testing.T) {
	dir := t.TempDir()
	binFile := filepath.Join(dir, "a.bin")
	if err := os.WriteFile(binFile, []byte{0x00, 0x01, 0x02}, 0o644); err != nil {
		t.Fatalf("write bin: %v", err)
	}
	if !IsLikelyBinaryFile(binFile) {
		t.Fatalf("expected binary detection true")
	}

	controlFile := filepath.Join(dir, "control.txt")
	if err := os.WriteFile(controlFile, []byte{0x14, 0x15, 0x16, 0x17, 0x18}, 0o644); err != nil {
		t.Fatalf("write control: %v", err)
	}
	if !IsLikelyBinaryFile(controlFile) {
		t.Fatalf("expected control-byte detection true")
	}

	textFile := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(textFile, []byte("hello"), 0o644); err != nil {
		t.Fatalf("write txt: %v", err)
	}
	if IsLikelyBinaryFile(textFile) {
		t.Fatalf("expected text detection false")
	}
}
