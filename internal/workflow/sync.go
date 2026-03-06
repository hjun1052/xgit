package workflow

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	cfgpkg "github.com/hjun1052/xgit/internal/config"
)

type SyncOptions struct {
	WriteReport bool
	Fix         bool
}

func RunSync(_ context.Context, _ *cfgpkg.Config, opts SyncOptions) error {
	report := buildSyncReport()
	fmt.Println(report)

	if opts.WriteReport {
		if err := os.MkdirAll(".xgit", 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(".xgit", "sync-report.md"), []byte(report+"\n"), 0o644); err != nil {
			return err
		}
		fmt.Println("Wrote .xgit/sync-report.md")
	}
	if opts.Fix {
		if err := writeEnvExample(); err != nil {
			return err
		}
		fmt.Println("Generated .env.example template")
	}
	return nil
}

func buildSyncReport() string {
	var b strings.Builder
	b.WriteString("# xgit sync report\n\n")
	b.WriteString(fmt.Sprintf("- OS: %s/%s\n", runtime.GOOS, runtime.GOARCH))
	b.WriteString("- Tool availability:\n")
	for _, tool := range []string{"git", "go", "node", "npm", "pnpm", "python3", "pytest"} {
		if path, err := exec.LookPath(tool); err == nil {
			b.WriteString(fmt.Sprintf("  - %s: %s\n", tool, path))
		} else {
			b.WriteString(fmt.Sprintf("  - %s: missing\n", tool))
		}
	}

	b.WriteString("\n- Detected project hints:\n")
	hints := []struct {
		File string
		Name string
	}{
		{"go.mod", "Go"},
		{"package.json", "Node.js"},
		{"pyproject.toml", "Python"},
		{"requirements.txt", "Python"},
		{"Dockerfile", "Docker"},
	}
	found := false
	for _, h := range hints {
		if _, err := os.Stat(h.File); err == nil {
			found = true
			b.WriteString(fmt.Sprintf("  - %s (%s)\n", h.File, h.Name))
		}
	}
	if !found {
		b.WriteString("  - no known manifests detected\n")
	}

	return b.String()
}

func writeEnvExample() error {
	if _, err := os.Stat(".env.example"); err == nil {
		return nil
	}
	content := "OPENAI_API_KEY=\nANTHROPIC_API_KEY=\n"
	return os.WriteFile(".env.example", []byte(content), 0o644)
}
