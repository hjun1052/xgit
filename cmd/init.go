package cmd

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"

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
	var wizard bool

	cmd := &cobra.Command{
		Use:   "init",
		Short: "Initialize xgit config with guided setup",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := cfgpkg.Load()
			if err != nil {
				return err
			}

			if wizard {
				if nonInteractive {
					return fmt.Errorf("--wizard cannot be used with --non-interactive")
				}
				if err := runInitWizard(cfg, &provider, &model, &approval, &validation, &testCommand, &apiKey, &apiKeyEnv); err != nil {
					return err
				}
			} else if !nonInteractive {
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

			printInitSummary(cfg)
			return nil
		},
	}

	cmd.Flags().StringVar(&provider, "provider", "", "Default provider (openai|claude|codex-cli|ollama)")
	cmd.Flags().StringVar(&model, "model", "", "Default model")
	cmd.Flags().StringVar(&approval, "approval", "", "Approval mode (manual|auto)")
	cmd.Flags().StringVar(&validation, "validation", "", "Validation mode (auto-detect|off)")
	cmd.Flags().StringVar(&testCommand, "test-command", "", "Default test command")
	cmd.Flags().StringVar(&apiKey, "api-key", "", "API key to store in keyring for selected provider")
	cmd.Flags().StringVar(&apiKeyEnv, "api-key-env", "", "API key environment variable name")
	cmd.Flags().BoolVar(&nonInteractive, "non-interactive", false, "Disable interactive prompts")
	cmd.Flags().BoolVar(&wizard, "wizard", false, "Run interactive setup wizard with numbered choices")
	return cmd
}

type wizardChoice struct {
	Value string
	Label string
}

var promptInputCheck = detectPromptInteractiveInput
var lookupPath = exec.LookPath
var apiKeyStatus = secrets.APIKeyStatus

var (
	promptReaderMu     sync.Mutex
	cachedPromptReader *bufio.Reader
	cachedPromptSource *os.File
)

func promptWithDefault(label, defaultValue string) string {
	interactive, err := promptInputCheck()
	if err != nil || !interactive {
		return defaultValue
	}

	display := defaultValue
	if display == "" {
		display = "(none)"
	}
	line, err := readPromptLine(fmt.Sprintf("%s [%s]: ", label, display))
	if err != nil {
		return defaultValue
	}
	line = strings.TrimSpace(line)
	if line == "" {
		return defaultValue
	}
	return line
}

func detectPromptInteractiveInput() (bool, error) {
	stat, err := os.Stdin.Stat()
	if err != nil {
		return false, err
	}
	return (stat.Mode() & os.ModeCharDevice) != 0, nil
}

func readPromptLine(prompt string) (string, error) {
	fmt.Print(prompt)

	promptReaderMu.Lock()
	defer promptReaderMu.Unlock()
	if cachedPromptReader == nil || cachedPromptSource != os.Stdin {
		cachedPromptSource = os.Stdin
		cachedPromptReader = bufio.NewReader(os.Stdin)
	}

	line, err := cachedPromptReader.ReadString('\n')
	if err != nil {
		if err == io.EOF {
			return strings.TrimSpace(line), nil
		}
		return "", err
	}
	return strings.TrimSpace(line), nil
}

func promptYesNo(label string, defaultYes bool) bool {
	interactive, err := promptInputCheck()
	if err != nil || !interactive {
		return defaultYes
	}

	defaultLabel := "y/N"
	if defaultYes {
		defaultLabel = "Y/n"
	}
	line, err := readPromptLine(fmt.Sprintf("%s [%s]: ", label, defaultLabel))
	if err != nil {
		return defaultYes
	}
	if line == "" {
		return defaultYes
	}
	switch strings.ToLower(strings.TrimSpace(line)) {
	case "y", "yes":
		return true
	case "n", "no":
		return false
	default:
		return defaultYes
	}
}

func promptChoice(label string, options []wizardChoice, defaultValue string) string {
	interactive, err := promptInputCheck()
	if err != nil || !interactive {
		return defaultValue
	}
	defaultIndex := 1
	for i, option := range options {
		if option.Value == defaultValue {
			defaultIndex = i + 1
			break
		}
	}
	fmt.Println(label)
	for i, option := range options {
		fmt.Printf("  %d) %s\n", i+1, option.Label)
	}

	for {
		line, err := readPromptLine(fmt.Sprintf("Select [%d]: ", defaultIndex))
		if err != nil {
			return defaultValue
		}
		if line == "" {
			return defaultValue
		}
		for i, option := range options {
			if line == option.Value {
				return option.Value
			}
			if line == fmt.Sprintf("%d", i+1) {
				return option.Value
			}
		}
		fmt.Println("Please enter one of the listed numbers.")
	}
}

func runInitWizard(cfg *cfgpkg.Config, provider, model, approval, validation, testCommand, apiKey, apiKeyEnv *string) error {
	interactive, err := promptInputCheck()
	if err != nil {
		return err
	}
	if !interactive {
		return fmt.Errorf("wizard requires an interactive terminal")
	}

	fmt.Println("xgit guided setup")
	fmt.Println()

	defaultProvider := strings.TrimSpace(*provider)
	if defaultProvider == "" {
		defaultProvider = recommendedProvider(cfg)
	}
	*provider = promptChoice("[1/4] Choose provider", providerChoices(cfg), defaultProvider)

	if *model == "" {
		if providerModel := cfg.Provider(*provider).Model; providerModel != "" {
			*model = providerModel
		}
	}

	fmt.Println()
	fmt.Println("[2/4] Provider access")
	configureProviderAccess(cfg, *provider, apiKey, apiKeyEnv)

	fmt.Println()
	*approval = promptChoice("[3/4] Approval mode", []wizardChoice{
		{Value: "manual", Label: "manual (recommended)"},
		{Value: "auto", Label: "auto"},
	}, withFallback(*approval, cfg.ApprovalMode, "manual"))

	*validation = promptChoice("Validation mode", []wizardChoice{
		{Value: "auto-detect", Label: "auto-detect (recommended)"},
		{Value: "off", Label: "off"},
	}, withFallback(*validation, cfg.ValidationMode, "auto-detect"))

	if *testCommand == "" && promptYesNo("Set a default test command now?", false) {
		*testCommand = promptWithDefault("Test command", cfg.TestCommand)
	}

	fmt.Println()
	fmt.Println("[4/4] Finishing setup...")
	return nil
}

func providerChoices(cfg *cfgpkg.Config) []wizardChoice {
	return []wizardChoice{
		{Value: "openai", Label: "OpenAI" + providerStatusSuffix(cfg, "openai")},
		{Value: "codex-cli", Label: "Codex CLI" + providerStatusSuffix(cfg, "codex-cli")},
		{Value: "ollama", Label: "Ollama" + providerStatusSuffix(cfg, "ollama")},
		{Value: "claude", Label: "Claude" + providerStatusSuffix(cfg, "claude")},
		{Value: "mock", Label: "Mock (local testing only)"},
	}
}

func providerStatusSuffix(cfg *cfgpkg.Config, provider string) string {
	switch provider {
	case "openai", "claude":
		if src, ok := apiKeyStatus(cfg, provider); ok {
			return fmt.Sprintf(" (%s detected)", src)
		}
		return " (needs API key)"
	case "codex-cli":
		bin := cfg.Provider("codex-cli").BinaryPath
		if bin == "" {
			bin = "codex"
		}
		if path, err := lookupPath(bin); err == nil {
			return fmt.Sprintf(" (%s)", path)
		}
		return " (not found in PATH)"
	case "ollama":
		if path, err := lookupPath("ollama"); err == nil {
			return fmt.Sprintf(" (%s)", path)
		}
		return " (not found in PATH)"
	default:
		return ""
	}
}

func recommendedProvider(cfg *cfgpkg.Config) string {
	for _, provider := range []string{"openai", "codex-cli", "ollama", "claude"} {
		switch provider {
		case "openai", "claude":
			if _, ok := apiKeyStatus(cfg, provider); ok {
				return provider
			}
		case "codex-cli":
			bin := cfg.Provider(provider).BinaryPath
			if bin == "" {
				bin = "codex"
			}
			if _, err := lookupPath(bin); err == nil {
				return provider
			}
		case "ollama":
			if _, err := lookupPath("ollama"); err == nil {
				return provider
			}
		}
	}
	return cfg.DefaultProvider
}

func configureProviderAccess(cfg *cfgpkg.Config, provider string, apiKey, apiKeyEnv *string) {
	switch provider {
	case "openai", "claude":
		defaultEnv := cfg.Provider(provider).APIKeyEnv
		if src, ok := apiKeyStatus(cfg, provider); ok {
			fmt.Printf("Detected existing %s credentials (%s).\n", provider, src)
			if strings.HasPrefix(src, "env:") {
				*apiKeyEnv = defaultEnv
			}
			return
		}

		choice := promptChoice("How would you like to configure credentials?", []wizardChoice{
			{Value: "env", Label: fmt.Sprintf("Set %s later in your shell (recommended)", defaultEnv)},
			{Value: "paste", Label: "Paste API key now and store it in the OS keyring"},
			{Value: "skip", Label: "Skip for now"},
		}, "env")

		switch choice {
		case "paste":
			fmt.Println("API key input will be visible in the terminal.")
			key := strings.TrimSpace(promptWithDefault("API key", ""))
			if key != "" {
				*apiKey = key
			}
			*apiKeyEnv = defaultEnv
		case "env", "skip":
			*apiKeyEnv = defaultEnv
			if choice == "env" {
				fmt.Printf("Next step after install: export %s=...\n", defaultEnv)
			}
		}
	case "codex-cli":
		fmt.Println("Codex CLI works best when the `codex` binary is already available in PATH.")
	case "ollama":
		fmt.Println("Ollama requires the local `ollama` binary and a running model endpoint.")
	case "mock":
		fmt.Println("Mock provider is useful for local testing only.")
	}
}

func printInitSummary(cfg *cfgpkg.Config) {
	path, _ := cfgpkg.ConfigPath()
	fmt.Printf("xgit initialized. config: %s\n", path)
	fmt.Printf("provider=%s model=%s approval=%s validation=%s\n", cfg.DefaultProvider, cfg.DefaultModel, cfg.ApprovalMode, cfg.ValidationMode)

	ready, next := setupReadiness(cfg)
	if ready {
		fmt.Println("ready=yes")
	} else {
		fmt.Println("ready=no")
		if next != "" {
			fmt.Printf("next=%s\n", next)
		}
	}
}

func setupReadiness(cfg *cfgpkg.Config) (bool, string) {
	switch cfg.DefaultProvider {
	case "openai", "claude":
		pc := cfg.Provider(cfg.DefaultProvider)
		if src, ok := apiKeyStatus(cfg, cfg.DefaultProvider); ok {
			return true, fmt.Sprintf("credentials available (%s)", src)
		}
		return false, fmt.Sprintf("set %s or store an API key with `xgit config set api-key %s <key>`", pc.APIKeyEnv, cfg.DefaultProvider)
	case "codex-cli":
		bin := cfg.Provider("codex-cli").BinaryPath
		if bin == "" {
			bin = "codex"
		}
		if _, err := lookupPath(bin); err == nil {
			return true, "codex CLI detected"
		}
		return false, fmt.Sprintf("install `%s` or switch providers with `xgit init --wizard`", bin)
	case "ollama":
		if _, err := lookupPath("ollama"); err == nil {
			return true, "ollama detected"
		}
		return false, "install ollama or switch providers with `xgit init --wizard`"
	case "mock":
		return true, "mock provider ready for local testing"
	default:
		return false, "run `xgit init --wizard` to complete setup"
	}
}

func withFallback(primary string, fallback ...string) string {
	primary = strings.TrimSpace(primary)
	if primary != "" {
		return primary
	}
	for _, candidate := range fallback {
		candidate = strings.TrimSpace(candidate)
		if candidate != "" {
			return candidate
		}
	}
	return ""
}
