package workflow

import (
	"fmt"

	"github.com/hjun1052/xgit/internal/ui"
)

type executionSummary struct {
	Command  string
	Status   string
	Warnings []string
	Skipped  []string
	Fatal    string
}

func newExecutionSummary(command string) *executionSummary {
	return &executionSummary{Command: command, Status: "success"}
}

func (s *executionSummary) addWarning(msg string) {
	s.Warnings = append(s.Warnings, msg)
	if s.Status == "success" {
		s.Status = "partial"
	}
}

func (s *executionSummary) addSkipped(msg string) {
	s.Skipped = append(s.Skipped, msg)
	if s.Status == "success" {
		s.Status = "partial"
	}
}

func (s *executionSummary) markFailed(err error) {
	s.Status = "failed"
	if err != nil {
		s.Fatal = err.Error()
	}
}

func (s *executionSummary) print() {
	status := s.Status
	switch s.Status {
	case "success":
		status = ui.Success(s.Status)
	case "partial":
		status = ui.Warning(s.Status)
	case "failed":
		status = ui.Error(s.Status)
	}

	fmt.Printf("\n%s\n", ui.Bold(fmt.Sprintf("Summary [%s]: %s", s.Command, status)))
	if s.Fatal != "" {
		fmt.Printf("- %s %s\n", ui.Error("error:"), s.Fatal)
	}
	for _, msg := range s.Warnings {
		fmt.Printf("- %s %s\n", ui.Warning("warning:"), msg)
	}
	for _, msg := range s.Skipped {
		fmt.Printf("- %s %s\n", ui.Muted("skipped:"), msg)
	}
}
