package model

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type ClaudeProvider struct {
	endpoint string
	model    string
	apiKey   string
	timeout  time.Duration
}

func (p *ClaudeProvider) Name() string { return "claude" }

func (p *ClaudeProvider) Generate(ctx context.Context, req Request) (Response, error) {
	payload := map[string]any{
		"model":      p.model,
		"max_tokens": 2048,
		"messages": []map[string]string{
			{"role": "user", "content": req.UserPrompt},
		},
	}
	if req.SystemPrompt != "" {
		payload["system"] = req.SystemPrompt
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return Response{}, err
	}

	httpClient := &http.Client{Timeout: p.timeout}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, p.endpoint, bytes.NewReader(body))
	if err != nil {
		return Response{}, err
	}
	httpReq.Header.Set("x-api-key", p.apiKey)
	httpReq.Header.Set("anthropic-version", "2023-06-01")
	httpReq.Header.Set("content-type", "application/json")

	resp, err := httpClient.Do(httpReq)
	if err != nil {
		return Response{}, err
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return Response{}, fmt.Errorf("claude error (%d): %s", resp.StatusCode, strings.TrimSpace(string(respBody)))
	}

	result := parseClaudeResponseText(respBody)
	if result == "" {
		return Response{}, fmt.Errorf("claude returned empty content")
	}
	return Response{Text: result}, nil
}

func parseClaudeResponseText(respBody []byte) string {
	var parsed struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
	}
	if err := json.Unmarshal(respBody, &parsed); err == nil {
		var pieces []string
		for _, content := range parsed.Content {
			if strings.TrimSpace(content.Text) != "" {
				pieces = append(pieces, content.Text)
			}
		}
		result := strings.TrimSpace(strings.Join(pieces, "\n"))
		if result != "" {
			return result
		}
	}

	var generic map[string]any
	if err := json.Unmarshal(respBody, &generic); err == nil {
		if content, ok := generic["content"].([]any); ok {
			var pieces []string
			for _, item := range content {
				m, _ := item.(map[string]any)
				text, _ := m["text"].(string)
				text = strings.TrimSpace(text)
				if text != "" {
					pieces = append(pieces, text)
				}
			}
			if len(pieces) > 0 {
				return strings.Join(pieces, "\n")
			}
		}
	}

	parts := extractJSONStringFieldsLoose(respBody, "text")
	if len(parts) == 0 {
		return ""
	}
	return strings.TrimSpace(strings.Join(parts, "\n"))
}
