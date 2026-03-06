package config

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"github.com/BurntSushi/toml"
)

const defaultFileName = "config.toml"

type ProviderConfig struct {
	Model          string `toml:"model"`
	Endpoint       string `toml:"endpoint"`
	TimeoutSeconds int    `toml:"timeout_seconds"`
	APIKeyEnv      string `toml:"api_key_env"`
	BinaryPath     string `toml:"binary_path"`
}

type Config struct {
	DefaultProvider    string                    `toml:"default_provider"`
	DefaultModel       string                    `toml:"default_model"`
	ApprovalMode       string                    `toml:"approval_mode"`
	ValidationMode     string                    `toml:"validation_mode"`
	TestCommand        string                    `toml:"test_command"`
	AllowShellCommands bool                      `toml:"allow_shell_commands"`
	PromptRedaction    bool                      `toml:"prompt_redaction"`
	Providers          map[string]ProviderConfig `toml:"providers"`
	Aliases            map[string][]string       `toml:"aliases"`
}

func Default() *Config {
	return &Config{
		DefaultProvider:    "openai",
		DefaultModel:       "gpt-5-codex",
		ApprovalMode:       "manual",
		ValidationMode:     "auto-detect",
		TestCommand:        "",
		AllowShellCommands: false,
		PromptRedaction:    true,
		Providers: map[string]ProviderConfig{
			"openai": {
				Model:          "gpt-5-codex",
				Endpoint:       "https://api.openai.com/v1/responses",
				TimeoutSeconds: 90,
				APIKeyEnv:      "OPENAI_API_KEY",
			},
			"claude": {
				Model:          "claude-sonnet-4-20250514",
				Endpoint:       "https://api.anthropic.com/v1/messages",
				TimeoutSeconds: 90,
				APIKeyEnv:      "ANTHROPIC_API_KEY",
			},
			"codex-cli": {
				BinaryPath:     "codex",
				TimeoutSeconds: 120,
			},
			"ollama": {
				Model:          "qwen2.5-coder:14b",
				Endpoint:       "http://localhost:11434/api/generate",
				TimeoutSeconds: 120,
			},
			"mock": {
				Model:          "mock-v1",
				TimeoutSeconds: 5,
			},
		},
		Aliases: map[string][]string{},
	}
}

func configDir() (string, error) {
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		return filepath.Join(xdg, "xgit"), nil
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	if runtime.GOOS == "windows" {
		if appData := os.Getenv("APPDATA"); appData != "" {
			return filepath.Join(appData, "xgit"), nil
		}
	}

	return filepath.Join(home, ".config", "xgit"), nil
}

func configPath() (string, error) {
	dir, err := configDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, defaultFileName), nil
}

func ConfigDir() (string, error) {
	return configDir()
}

func ConfigPath() (string, error) {
	return configPath()
}

func Load() (*Config, error) {
	path, err := configPath()
	if err != nil {
		return nil, err
	}

	cfg := Default()
	if _, err := os.Stat(path); os.IsNotExist(err) {
		if err := Save(cfg); err != nil {
			return nil, err
		}
		return cfg, nil
	}

	if _, err := toml.DecodeFile(path, cfg); err != nil {
		return nil, fmt.Errorf("decode config: %w", err)
	}
	if cfg.Providers == nil {
		cfg.Providers = map[string]ProviderConfig{}
	}
	if cfg.Aliases == nil {
		cfg.Aliases = map[string][]string{}
	}
	return cfg, nil
}

func Save(cfg *Config) error {
	path, err := configPath()
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("create config directory: %w", err)
	}
	if runtime.GOOS != "windows" {
		_ = os.Chmod(dir, 0o700)
	}

	buf := &bytes.Buffer{}
	if err := toml.NewEncoder(buf).Encode(cfg); err != nil {
		return fmt.Errorf("encode config: %w", err)
	}
	return writeConfigAtomically(path, buf.Bytes())
}

func writeConfigAtomically(path string, data []byte) error {
	const filePerm = 0o600

	dir := filepath.Dir(path)
	tmpFile, err := os.CreateTemp(dir, ".config-*.tmp")
	if err != nil {
		return fmt.Errorf("create temp config file: %w", err)
	}
	tmpPath := tmpFile.Name()
	cleanup := true
	defer func() {
		_ = tmpFile.Close()
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()

	if runtime.GOOS != "windows" {
		if err := tmpFile.Chmod(filePerm); err != nil {
			return fmt.Errorf("set temp config permissions: %w", err)
		}
	}

	if _, err := tmpFile.Write(data); err != nil {
		return fmt.Errorf("write temp config file: %w", err)
	}
	if err := tmpFile.Sync(); err != nil {
		return fmt.Errorf("sync temp config file: %w", err)
	}
	if err := tmpFile.Close(); err != nil {
		return fmt.Errorf("close temp config file: %w", err)
	}

	if runtime.GOOS == "windows" {
		_ = os.Remove(path)
	}
	if err := os.Rename(tmpPath, path); err != nil {
		return fmt.Errorf("replace config file: %w", err)
	}
	cleanup = false

	if runtime.GOOS != "windows" {
		if err := os.Chmod(path, filePerm); err != nil {
			return fmt.Errorf("set config permissions: %w", err)
		}
	}
	return nil
}

func (c *Config) Provider(name string) ProviderConfig {
	if c.Providers == nil {
		c.Providers = map[string]ProviderConfig{}
	}
	if p, ok := c.Providers[name]; ok {
		return p
	}
	return ProviderConfig{}
}

func (c *Config) SetProvider(name string, p ProviderConfig) {
	if c.Providers == nil {
		c.Providers = map[string]ProviderConfig{}
	}
	c.Providers[name] = p
}

func SupportedProviders() []string {
	return []string{"openai", "claude", "codex-cli", "ollama", "mock"}
}

func IsSupportedProvider(name string) bool {
	for _, provider := range SupportedProviders() {
		if name == provider {
			return true
		}
	}
	return false
}

func (c *Config) PrettyString() string {
	buf := &bytes.Buffer{}
	fmt.Fprintf(buf, "default_provider = %s\n", c.DefaultProvider)
	fmt.Fprintf(buf, "default_model = %s\n", c.DefaultModel)
	fmt.Fprintf(buf, "approval_mode = %s\n", c.ApprovalMode)
	fmt.Fprintf(buf, "validation_mode = %s\n", c.ValidationMode)
	fmt.Fprintf(buf, "allow_shell_commands = %t\n", c.AllowShellCommands)
	fmt.Fprintf(buf, "prompt_redaction = %t\n", c.PromptRedaction)
	if c.TestCommand != "" {
		fmt.Fprintf(buf, "test_command = %s\n", c.TestCommand)
	}

	names := make([]string, 0, len(c.Providers))
	for name := range c.Providers {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		p := c.Providers[name]
		fmt.Fprintf(buf, "\n[providers.%s]\n", name)
		if p.Model != "" {
			fmt.Fprintf(buf, "model = %s\n", p.Model)
		}
		if p.Endpoint != "" {
			fmt.Fprintf(buf, "endpoint = %s\n", p.Endpoint)
		}
		if p.TimeoutSeconds > 0 {
			fmt.Fprintf(buf, "timeout_seconds = %d\n", p.TimeoutSeconds)
		}
		if p.APIKeyEnv != "" {
			fmt.Fprintf(buf, "api_key_env = %s\n", p.APIKeyEnv)
		}
		if p.BinaryPath != "" {
			fmt.Fprintf(buf, "binary_path = %s\n", p.BinaryPath)
		}
	}

	if len(c.Aliases) > 0 {
		aliasNames := make([]string, 0, len(c.Aliases))
		for name := range c.Aliases {
			aliasNames = append(aliasNames, name)
		}
		sort.Strings(aliasNames)
		fmt.Fprintf(buf, "\n[aliases]\n")
		for _, name := range aliasNames {
			steps := c.Aliases[name]
			escaped := make([]string, 0, len(steps))
			for _, step := range steps {
				escaped = append(escaped, fmt.Sprintf("%q", step))
			}
			fmt.Fprintf(buf, "%s = [%s]\n", name, strings.Join(escaped, ", "))
		}
	}
	return strings.TrimSpace(buf.String())
}
