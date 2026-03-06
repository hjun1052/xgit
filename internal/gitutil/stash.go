package gitutil

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

const featureStashPrefix = "xgit-feature:"

func StashFeature(name string, paths []string) error {
	if strings.TrimSpace(name) == "" {
		return fmt.Errorf("feature name is required")
	}
	args := []string{"stash", "push", "-m", featureStashPrefix + name}
	if len(paths) > 0 {
		args = append(args, "--")
		args = append(args, paths...)
	}
	cmd := exec.Command("git", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func ListFeatureStashes() ([]string, error) {
	out, err := runGit("stash", "list")
	if err != nil {
		return nil, err
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	var results []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.Contains(line, featureStashPrefix) {
			results = append(results, line)
		}
	}
	return results, nil
}

func FindFeatureStashRef(name string) (string, error) {
	stashes, err := ListFeatureStashes()
	if err != nil {
		return "", err
	}
	needle := featureStashPrefix + name
	for _, line := range stashes {
		if strings.Contains(line, needle) {
			if idx := strings.Index(line, ":"); idx > 0 {
				return line[:idx], nil
			}
		}
	}
	return "", fmt.Errorf("feature stash %q not found", name)
}

func ApplyStash(ref string, drop bool) error {
	if ref == "" {
		return fmt.Errorf("stash ref is empty")
	}
	verb := "apply"
	if drop {
		verb = "pop"
	}
	cmd := exec.Command("git", "stash", verb, ref)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return fmt.Errorf("git stash %s failed: %s", verb, msg)
	}
	fmt.Print(stdout.String())
	if s := strings.TrimSpace(stderr.String()); s != "" {
		fmt.Println(s)
	}
	return nil
}
