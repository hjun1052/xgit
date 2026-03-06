package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	cfgpkg "github.com/hjun1052/xgit/internal/config"
	"github.com/hjun1052/xgit/internal/secrets"
	"github.com/spf13/cobra"
)

func newInitCommand() *cobra.Command {
	var provider string
	var model string
	var approval string
	var validation string
	var testCommand string
	var apiKey string
	var apiKeyEnv string
	var nonInteractive bool

	cmd := &cobra.Command{
		Use:   "init",
		Short: "Initialize xgit config with guided setup",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := cfgpkg.Load()
			if err != nil {
				return err
			}

			if !nonInteractive {
				if provider == "" {
					provider = promptWithDefault("Provider (openai/claude/codex-cli/ollama)", cfg.DefaultProvider)
				}
				if model == "" {
					model = promptWithDefault("Default model", cfg.DefaultModel)
				}
				if approval == "" {
					approval = promptWithDefault("Approval mode (manual/auto)", cfg.ApprovalMode)
				}
				if validation == "" {
					validation = promptWithDefault("Validation mode (auto-detect/off)", cfg.ValidationMode)
				}
				if testCommand == "" {
					testCommand = promptWithDefault("Test command (optional)", cfg.TestCommand)
				}
				if apiKey == "" && apiKeyEnv == "" && (provider == "openai" || provider == "claude") {
					apiKeyEnv = promptWithDefault("API key env var (leave empty to keep default)", cfg.Provider(provider).APIKeyEnv)
				}
			}

			if provider != "" {
				if !cfgpkg.IsSupportedProvider(provider) {
					return fmt.Errorf("unsupported provider: %s", provider)
				}
				cfg.DefaultProvider = provider
				if model == "" {
					if providerModel := cfg.Provider(provider).Model; providerModel != "" {
						cfg.DefaultModel = providerModel
					}
				}
			}
			if model != "" {
				cfg.DefaultModel = model
				p := cfg.Provider(cfg.DefaultProvider)
				p.Model = model
				cfg.SetProvider(cfg.DefaultProvider, p)
			}
			if approval != "" {
				if approval != "manual" && approval != "auto" {
					return fmt.Errorf("approval must be manual or auto")
				}
				cfg.ApprovalMode = approval
			}
			if validation != "" {
				if validation != "auto-detect" && validation != "off" {
					return fmt.Errorf("validation must be auto-detect or off")
				}
				cfg.ValidationMode = validation
			}
			if testCommand != "" {
				cfg.TestCommand = testCommand
			}
			if apiKeyEnv != "" {
				p := cfg.Provider(cfg.DefaultProvider)
				p.APIKeyEnv = apiKeyEnv
				cfg.SetProvider(cfg.DefaultProvider, p)
			}
			if err := cfgpkg.Save(cfg); err != nil {
				return err
			}

			if apiKey != "" {
				if err := secrets.SetAPIKey(cfg.DefaultProvider, apiKey); err != nil {
					return err
				}
			}

			path, _ := cfgpkg.ConfigPath()
			fmt.Printf("xgit initialized. config: %s\n", path)
			fmt.Printf("provider=%s model=%s approval=%s validation=%s\n", cfg.DefaultProvider, cfg.DefaultModel, cfg.ApprovalMode, cfg.ValidationMode)
			return nil
		},
	}

	cmd.Flags().StringVar(&provider, "provider", "", "Default provider (openai|claude|codex-cli|ollama|mock)")
	cmd.Flags().StringVar(&model, "model", "", "Default model")
	cmd.Flags().StringVar(&approval, "approval", "", "Approval mode (manual|auto)")
	cmd.Flags().StringVar(&validation, "validation", "", "Validation mode (auto-detect|off)")
	cmd.Flags().StringVar(&testCommand, "test-command", "", "Default test command")
	cmd.Flags().StringVar(&apiKey, "api-key", "", "API key to store in keyring for selected provider")
	cmd.Flags().StringVar(&apiKeyEnv, "api-key-env", "", "API key environment variable name")
	cmd.Flags().BoolVar(&nonInteractive, "non-interactive", false, "Disable interactive prompts")
	return cmd
}

func promptWithDefault(label, defaultValue string) string {
	stat, err := os.Stdin.Stat()
	if err != nil || (stat.Mode()&os.ModeCharDevice) == 0 {
		return defaultValue
	}

	display := defaultValue
	if display == "" {
		display = "(none)"
	}
	fmt.Printf("%s [%s]: ", label, display)
	reader := bufio.NewReader(os.Stdin)
	line, err := reader.ReadString('\n')
	if err != nil {
		return defaultValue
	}
	line = strings.TrimSpace(line)
	if line == "" {
		return defaultValue
	}
	return line
}
