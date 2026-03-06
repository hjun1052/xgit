package workflow

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/hjun1052/xgit/internal/cmdparse"
	cfgpkg "github.com/hjun1052/xgit/internal/config"
	"github.com/hjun1052/xgit/internal/ui"
)

const maxAliasDepth = 8

// resolveAliasExecutable and spawnAliasCommand are injected in tests
// to avoid spawning the real process binary.
var resolveAliasExecutable = os.Executable
var spawnAliasCommand = exec.Command

func RunAlias(cfg *cfgpkg.Config, name string, extraArgs []string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("alias name is empty")
	}
	steps := cfg.Aliases[name]
	if len(steps) == 0 {
		return fmt.Errorf("alias %q not found", name)
	}

	stack := readAliasStack()
	if containsString(stack, name) {
		return fmt.Errorf("alias recursion detected: %s", strings.Join(append(stack, name), " -> "))
	}
	if len(stack) >= maxAliasDepth {
		return fmt.Errorf("alias depth exceeded (%d)", maxAliasDepth)
	}
	stack = append(stack, name)
	stackEnv := strings.Join(stack, ",")

	exe, err := resolveAliasExecutable()
	if err != nil {
		return err
	}

	for i, step := range steps {
		args, err := parseAliasStep(step)
		if err != nil {
			return fmt.Errorf("alias %q step %d parse failed: %w", name, i+1, err)
		}
		if len(args) == 0 {
			continue
		}
		if i == len(steps)-1 && len(extraArgs) > 0 {
			args = append(args, extraArgs...)
		}

		fmt.Printf("%s %s %d/%d: xgit %s\n", ui.Accent("Alias"), name, i+1, len(steps), strings.Join(args, " "))
		cmd := spawnAliasCommand(exe, args...)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		cmd.Stdin = os.Stdin
		cmd.Env = append(os.Environ(), "XGIT_ALIAS_STACK="+stackEnv)
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("alias %q failed at step %d: %w", name, i+1, err)
		}
	}
	fmt.Printf("%s\n", ui.Success(fmt.Sprintf("Alias %q finished.", name)))
	return nil
}

func parseAliasStep(step string) ([]string, error) {
	return cmdparse.ParseWords(step)
}

func readAliasStack() []string {
	raw := strings.TrimSpace(os.Getenv("XGIT_ALIAS_STACK"))
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	stack := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			stack = append(stack, p)
		}
	}
	return stack
}

func containsString(list []string, target string) bool {
	for _, item := range list {
		if item == target {
			return true
		}
	}
	return false
}
