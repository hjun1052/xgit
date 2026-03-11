package cmd

import (
	"fmt"
	"sort"
	"strings"

	cfgpkg "github.com/hjun1052/xgit/internal/config"
	"github.com/hjun1052/xgit/internal/workflow"
	"github.com/spf13/cobra"
)

func newAliasCommand() *cobra.Command {
	aliasCmd := &cobra.Command{
		Use:   "alias",
		Short: "Define and run xgit command aliases",
	}

	var setSteps []string
	setCmd := &cobra.Command{
		Use:   "set <name> [step...]",
		Short: "Create or update an alias",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := strings.TrimSpace(args[0])
			steps := normalizeAliasSteps(setSteps, args[1:])
			if len(steps) == 0 {
				return fmt.Errorf("provide at least one step via args or --step")
			}
			if err := validateAliasName(name); err != nil {
				return err
			}
			cfg, err := cfgpkg.Load()
			if err != nil {
				return err
			}
			if cfg.Aliases == nil {
				cfg.Aliases = map[string][]string{}
			}
			cfg.Aliases[name] = steps
			return cfgpkg.Save(cfg)
		},
	}
	setCmd.Flags().StringArrayVar(&setSteps, "step", nil, "Alias step (repeatable). Example: --step \"review --base main\"")
	aliasCmd.AddCommand(setCmd)

	aliasCmd.AddCommand(&cobra.Command{
		Use:   "remove <name>",
		Short: "Remove an alias",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := cfgpkg.Load()
			if err != nil {
				return err
			}
			if cfg.Aliases == nil {
				return nil
			}
			delete(cfg.Aliases, args[0])
			return cfgpkg.Save(cfg)
		},
	})

	aliasCmd.AddCommand(&cobra.Command{
		Use:   "list",
		Short: "List aliases",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := cfgpkg.Load()
			if err != nil {
				return err
			}
			if len(cfg.Aliases) == 0 {
				fmt.Println("No aliases configured.")
				return nil
			}
			names := make([]string, 0, len(cfg.Aliases))
			for name := range cfg.Aliases {
				names = append(names, name)
			}
			sort.Strings(names)
			for _, name := range names {
				fmt.Printf("- %s:\n", name)
				for i, step := range cfg.Aliases[name] {
					fmt.Printf("  %d) %s\n", i+1, step)
				}
			}
			return nil
		},
	})

	aliasCmd.AddCommand(&cobra.Command{
		Use:   "run <name> [args...]",
		Short: "Run a configured alias",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := cfgpkg.Load()
			if err != nil {
				return err
			}
			return workflow.RunAlias(cfg, args[0], args[1:])
		},
	})

	return aliasCmd
}

func registerAliasShortcuts(root *cobra.Command) {
	cfg, err := cfgpkg.Load()
	if err != nil || len(cfg.Aliases) == 0 {
		return
	}

	names := make([]string, 0, len(cfg.Aliases))
	for name := range cfg.Aliases {
		if hasCommandName(root, name) {
			continue
		}
		names = append(names, name)
	}
	sort.Strings(names)

	for _, aliasName := range names {
		name := aliasName
		cmd := &cobra.Command{
			Use:                name,
			Short:              "Run alias: " + name,
			Hidden:             true,
			DisableFlagParsing: true,
			RunE: func(cmd *cobra.Command, args []string) error {
				cfg, err := cfgpkg.Load()
				if err != nil {
					return err
				}
				return workflow.RunAlias(cfg, name, args)
			},
		}
		root.AddCommand(cmd)
	}
}

func hasCommandName(root *cobra.Command, name string) bool {
	for _, c := range root.Commands() {
		if c.Name() == name {
			return true
		}
	}
	return false
}

func normalizeAliasSteps(flagSteps, argSteps []string) []string {
	steps := flagSteps
	if len(steps) == 0 {
		steps = argSteps
	}
	out := make([]string, 0, len(steps))
	for _, step := range steps {
		step = strings.TrimSpace(step)
		if step != "" {
			out = append(out, step)
		}
	}
	return out
}

func validateAliasName(name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("alias name is empty")
	}
	if reservedAliasNames[name] {
		return fmt.Errorf("%q is a reserved command name", name)
	}
	for _, r := range name {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			continue
		}
		return fmt.Errorf("alias name contains invalid character: %q", r)
	}
	return nil
}

var reservedAliasNames = map[string]bool{
	"help":          true,
	"completion":    true,
	"config":        true,
	"alias":         true,
	"init":          true,
	"version":       true,
	"update":        true,
	"commit":        true,
	"auto":          true,
	"enhance":       true,
	"review":        true,
	"merge":         true,
	"rebase":        true,
	"safe-refactor": true,
	"pr-split":      true,
	"deadcode":      true,
	"hist-debug":    true,
	"compare":       true,
	"do-git":        true,
	"explain":       true,
	"why":           true,
	"map":           true,
	"test-fix":      true,
	"doc":           true,
	"feature":       true,
	"repo":          true,
	"sync":          true,
	"doctor":        true,
}
