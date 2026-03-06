package cmd

import (
	"testing"

	"github.com/spf13/cobra"
)

func TestRuntimeOptionsReadsFlags(t *testing.T) {
	c := &cobra.Command{Use: "test"}
	c.Flags().String("provider", "", "")
	c.Flags().String("model", "", "")
	if err := c.Flags().Set("provider", "mock"); err != nil {
		t.Fatalf("set provider: %v", err)
	}
	if err := c.Flags().Set("model", "mock-v2"); err != nil {
		t.Fatalf("set model: %v", err)
	}

	got := runtimeOptions(c)
	if got.Provider != "mock" {
		t.Fatalf("expected provider=mock, got %q", got.Provider)
	}
	if got.Model != "mock-v2" {
		t.Fatalf("expected model=mock-v2, got %q", got.Model)
	}
}
