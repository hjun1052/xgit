package workflow

import (
	"strings"
	"testing"
)

func TestBuildSyncReport(t *testing.T) {
	report := buildSyncReport()
	if !strings.Contains(report, "xgit sync report") {
		t.Fatalf("missing report header")
	}
	if !strings.Contains(report, "Tool availability") {
		t.Fatalf("missing tool section")
	}
}
