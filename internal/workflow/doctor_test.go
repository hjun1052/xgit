package workflow

import (
	"context"
	"strings"
	"testing"

	cfgpkg "github.com/hjun1052/xgit/internal/config"
)

func TestRunDoctorPrintsSummary(t *testing.T) {
	cfg := cfgpkg.Default()

	out := captureStdout(t, func() {
		if err := RunDoctor(context.Background(), cfg, DoctorOptions{}); err != nil {
			t.Fatalf("RunDoctor: %v", err)
		}
	})

	if !strings.Contains(out, "# xgit doctor") {
		t.Fatalf("expected doctor title, got %q", out)
	}
	if !strings.Contains(out, "Default provider:") {
		t.Fatalf("expected default provider line, got %q", out)
	}
	if !strings.Contains(out, "Prompt redaction:") {
		t.Fatalf("expected prompt redaction line, got %q", out)
	}
}
