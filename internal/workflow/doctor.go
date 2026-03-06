package workflow

import (
	"context"
	"fmt"
	"os/exec"
	"sort"

	cfgpkg "github.com/hjun1052/xgit/internal/config"
	"github.com/hjun1052/xgit/internal/secrets"
)

type DoctorOptions struct{}

func RunDoctor(_ context.Context, cfg *cfgpkg.Config, _ DoctorOptions) error {
	fmt.Println("# xgit doctor")

	providers := make([]string, 0, len(cfg.Providers))
	for name := range cfg.Providers {
		providers = append(providers, name)
	}
	sort.Strings(providers)

	for _, name := range providers {
		pc := cfg.Provider(name)
		fmt.Printf("\n[%s]\n", name)
		if pc.Model != "" {
			fmt.Printf("- model: %s\n", pc.Model)
		}
		if pc.Endpoint != "" {
			fmt.Printf("- endpoint: %s\n", pc.Endpoint)
		}
		if pc.TimeoutSeconds > 0 {
			fmt.Printf("- timeout: %ds\n", pc.TimeoutSeconds)
		}

		switch name {
		case "openai", "claude":
			if src, ok := secrets.APIKeyStatus(cfg, name); ok {
				fmt.Printf("- api_key: ok (%s)\n", src)
			} else {
				fmt.Println("- api_key: missing")
			}
		case "codex-cli":
			bin := pc.BinaryPath
			if bin == "" {
				bin = "codex"
			}
			if path, err := exec.LookPath(bin); err == nil {
				fmt.Printf("- binary: ok (%s)\n", path)
			} else {
				fmt.Printf("- binary: missing (%s)\n", bin)
			}
		case "ollama":
			if path, err := exec.LookPath("ollama"); err == nil {
				fmt.Printf("- ollama binary: ok (%s)\n", path)
			} else {
				fmt.Println("- ollama binary: missing")
			}
		}
	}

	fmt.Println("\nDefault provider:", cfg.DefaultProvider)
	fmt.Println("Approval mode:", cfg.ApprovalMode)
	fmt.Println("Validation mode:", cfg.ValidationMode)
	fmt.Println("Allow shell commands:", cfg.AllowShellCommands)
	fmt.Println("Prompt redaction:", cfg.PromptRedaction)
	return nil
}
