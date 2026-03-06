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

type OpenAIProvider struct {
	endpoint string
	model    string
	apiKey   string
	timeout  time.Duration
}

func (p *OpenAIProvider) Name() string { return "openai" }

func (p *OpenAIProvider) Generate(ctx context.Context, req Request) (Response, error) {
	payload := map[string]any{
		"model": p.model,
		"input": req.UserPrompt,
	}
	if req.SystemPrompt != "" {
		payload["instructions"] = req.SystemPrompt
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
	httpReq.Header.Set("Authorization", "Bearer "+p.apiKey)
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := httpClient.Do(httpReq)
	if err != nil {
		return Response{}, err
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return Response{}, fmt.Errorf("openai error (%d): %s", resp.StatusCode, strings.TrimSpace(string(respBody)))
	}

	text := parseOpenAIResponseText(respBody)
	if strings.TrimSpace(text) == "" {
		return Response{}, fmt.Errorf("openai returned empty response")
	}
	return Response{Text: text}, nil
}

func parseOpenAIResponseText(respBody []byte) string {
	var typed struct {
		OutputText string `json:"output_text"`
	}
	if err := json.Unmarshal(respBody, &typed); err == nil && strings.TrimSpace(typed.OutputText) != "" {
		return typed.OutputText
	}

	var generic map[string]any
	if err := json.Unmarshal(respBody, &generic); err != nil {
		if loose := extractJSONStringFieldLoose(respBody, "output_text"); loose != "" {
			return loose
		}
		parts := extractJSONStringFieldsLoose(respBody, "text")
		return strings.Join(parts, "\n")
	}
	if value, ok := generic["output_text"].(string); ok {
		return value
	}

	// fallback for nested response shapes
	if arr, ok := generic["output"].([]any); ok {
		var parts []string
		for _, item := range arr {
			m, _ := item.(map[string]any)
			content, _ := m["content"].([]any)
			for _, c := range content {
				cm, _ := c.(map[string]any)
				if txt, ok := cm["text"].(string); ok {
					parts = append(parts, txt)
				}
			}
		}
		return strings.Join(parts, "\n")
	}
	if loose := extractJSONStringFieldLoose(respBody, "output_text"); loose != "" {
		return loose
	}
	parts := extractJSONStringFieldsLoose(respBody, "text")
	return strings.Join(parts, "\n")
}
