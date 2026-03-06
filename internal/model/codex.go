package model

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

type CodexCLIProvider struct {
	binary  string
	timeout time.Duration
}

func (p *CodexCLIProvider) Name() string { return "codex-cli" }

func (p *CodexCLIProvider) Generate(ctx context.Context, req Request) (Response, error) {
	prompt := req.UserPrompt
	if req.SystemPrompt != "" {
		prompt = req.SystemPrompt + "\n\n" + req.UserPrompt
	}

	tCtx, cancel := context.WithTimeout(ctx, p.timeout)
	defer cancel()

	lastMsgFile, err := os.CreateTemp("", "xgit-codex-last-message-*.txt")
	if err != nil {
		return Response{}, fmt.Errorf("create temp output file: %w", err)
	}
	lastMsgPath := lastMsgFile.Name()
	_ = lastMsgFile.Close()
	defer os.Remove(lastMsgPath)

	cmd := exec.CommandContext(tCtx, p.binary,
		"exec",
		"--skip-git-repo-check",
		"--output-last-message",
		lastMsgPath,
		"--json",
		prompt,
	)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return Response{}, fmt.Errorf("codex cli failed: %w (%s)", err, strings.TrimSpace(stderr.String()))
	}

	text := ""
	if b, err := os.ReadFile(lastMsgPath); err == nil {
		text = strings.TrimSpace(string(b))
	}
	if text == "" {
		text = parseCodexJSONL(stdout.String())
	}
	if text == "" {
		text = strings.TrimSpace(stdout.String())
	}
	if text == "" {
		return Response{}, fmt.Errorf("codex cli returned empty output")
	}
	return Response{Text: text}, nil
}

func parseCodexJSONL(out string) string {
	lines := strings.Split(out, "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		line := strings.TrimSpace(lines[i])
		if line == "" {
			continue
		}
		var payload map[string]any
		if err := json.Unmarshal([]byte(line), &payload); err != nil {
			continue
		}
		if value, ok := payload["output_last_message"].(string); ok && strings.TrimSpace(value) != "" {
			return value
		}
		if value, ok := payload["last_message"].(string); ok && strings.TrimSpace(value) != "" {
			return value
		}
		if value, ok := payload["text"].(string); ok && strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}
