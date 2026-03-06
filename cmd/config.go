package cmd

import (
	"fmt"
	"strings"

	cfgpkg "github.com/hjun1052/xgit/internal/config"
	"github.com/hjun1052/xgit/internal/secrets"
	"github.com/spf13/cobra"
)

func newConfigCommand() *cobra.Command {
	cfgCmd := &cobra.Command{
		Use:   "config",
		Short: "Manage xgit config",
	}

	cfgCmd.AddCommand(
		newConfigShowCommand(),
		newConfigSetCommand(),
	)
	return cfgCmd
}

func newConfigShowCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "show",
		Short: "Show current config",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := cfgpkg.Load()
			if err != nil {
				return err
			}
			fmt.Println(cfg.PrettyString())
			return nil
		},
	}
}

func newConfigSetCommand() *cobra.Command {
	setCmd := &cobra.Command{Use: "set", Short: "Set config values"}

	setCmd.AddCommand(&cobra.Command{
		Use:   "provider <name>",
		Short: "Set default provider",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if !cfgpkg.IsSupportedProvider(args[0]) {
				return fmt.Errorf("unsupported provider: %s", args[0])
			}
			cfg, err := cfgpkg.Load()
			if err != nil {
				return err
			}
			cfg.DefaultProvider = args[0]
			return cfgpkg.Save(cfg)
		},
	})

	setCmd.AddCommand(&cobra.Command{
		Use:   "model <name>",
		Short: "Set default model",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := cfgpkg.Load()
			if err != nil {
				return err
			}
			cfg.DefaultModel = args[0]
			return cfgpkg.Save(cfg)
		},
	})

	setCmd.AddCommand(&cobra.Command{
		Use:   "approval <manual|auto>",
		Short: "Set approval mode",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if args[0] != "manual" && args[0] != "auto" {
				return fmt.Errorf("approval must be manual or auto")
			}
			cfg, err := cfgpkg.Load()
			if err != nil {
				return err
			}
			cfg.ApprovalMode = args[0]
			return cfgpkg.Save(cfg)
		},
	})

	setCmd.AddCommand(&cobra.Command{
		Use:   "validation <auto-detect|off>",
		Short: "Set validation mode",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if args[0] != "auto-detect" && args[0] != "off" {
				return fmt.Errorf("validation must be auto-detect or off")
			}
			cfg, err := cfgpkg.Load()
			if err != nil {
				return err
			}
			cfg.ValidationMode = args[0]
			return cfgpkg.Save(cfg)
		},
	})

	setCmd.AddCommand(&cobra.Command{
		Use:   "test-command <shell-cmd>",
		Short: "Set explicit test command used in validation",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := cfgpkg.Load()
			if err != nil {
				return err
			}
			cfg.TestCommand = args[0]
			return cfgpkg.Save(cfg)
		},
	})

	setCmd.AddCommand(&cobra.Command{
		Use:   "allow-shell <on|off>",
		Short: "Allow shell-based command execution for test/bisect commands",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			v := strings.ToLower(strings.TrimSpace(args[0]))
			var enabled bool
			switch v {
			case "on", "true", "1", "yes":
				enabled = true
			case "off", "false", "0", "no":
				enabled = false
			default:
				return fmt.Errorf("allow-shell must be on or off")
			}
			cfg, err := cfgpkg.Load()
			if err != nil {
				return err
			}
			cfg.AllowShellCommands = enabled
			return cfgpkg.Save(cfg)
		},
	})

	setCmd.AddCommand(&cobra.Command{
		Use:   "prompt-redaction <on|off>",
		Short: "Enable or disable prompt secret redaction before model calls",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			v := strings.ToLower(strings.TrimSpace(args[0]))
			var enabled bool
			switch v {
			case "on", "true", "1", "yes":
				enabled = true
			case "off", "false", "0", "no":
				enabled = false
			default:
				return fmt.Errorf("prompt-redaction must be on or off")
			}
			cfg, err := cfgpkg.Load()
			if err != nil {
				return err
			}
			cfg.PromptRedaction = enabled
			return cfgpkg.Save(cfg)
		},
	})

	setCmd.AddCommand(&cobra.Command{
		Use:   "api-key <provider> <key>",
		Short: "Store provider API key in OS keyring",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return secrets.SetAPIKey(args[0], args[1])
		},
	})

	setCmd.AddCommand(&cobra.Command{
		Use:   "api-key-env <provider> <env-name>",
		Short: "Set API key env variable name for provider",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := cfgpkg.Load()
			if err != nil {
				return err
			}
			pc := cfg.Provider(args[0])
			pc.APIKeyEnv = args[1]
			cfg.SetProvider(args[0], pc)
			return cfgpkg.Save(cfg)
		},
	})

	setCmd.AddCommand(&cobra.Command{
		Use:   "provider-model <provider> <model>",
		Short: "Set model for a specific provider",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := cfgpkg.Load()
			if err != nil {
				return err
			}
			pc := cfg.Provider(args[0])
			pc.Model = args[1]
			cfg.SetProvider(args[0], pc)
			return cfgpkg.Save(cfg)
		},
	})

	setCmd.AddCommand(&cobra.Command{
		Use:   "provider-endpoint <provider> <endpoint>",
		Short: "Set endpoint for a specific provider",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := cfgpkg.Load()
			if err != nil {
				return err
			}
			pc := cfg.Provider(args[0])
			pc.Endpoint = args[1]
			cfg.SetProvider(args[0], pc)
			return cfgpkg.Save(cfg)
		},
	})

	setCmd.AddCommand(&cobra.Command{
		Use:   "provider-timeout <provider> <seconds>",
		Short: "Set timeout seconds for a specific provider",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := cfgpkg.Load()
			if err != nil {
				return err
			}
			var seconds int
			if _, err := fmt.Sscanf(args[1], "%d", &seconds); err != nil || seconds <= 0 {
				return fmt.Errorf("seconds must be a positive integer")
			}
			pc := cfg.Provider(args[0])
			pc.TimeoutSeconds = seconds
			cfg.SetProvider(args[0], pc)
			return cfgpkg.Save(cfg)
		},
	})

	setCmd.AddCommand(&cobra.Command{
		Use:   "provider-binary <provider> <path>",
		Short: "Set binary path for CLI-based provider",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := cfgpkg.Load()
			if err != nil {
				return err
			}
			pc := cfg.Provider(args[0])
			pc.BinaryPath = args[1]
			cfg.SetProvider(args[0], pc)
			return cfgpkg.Save(cfg)
		},
	})

	return setCmd
}
