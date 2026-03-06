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

type OllamaProvider struct {
	endpoint string
	model    string
	timeout  time.Duration
}

func (p *OllamaProvider) Name() string { return "ollama" }

func (p *OllamaProvider) Generate(ctx context.Context, req Request) (Response, error) {
	prompt := req.UserPrompt
	if req.SystemPrompt != "" {
		prompt = req.SystemPrompt + "\n\n" + req.UserPrompt
	}
	payload := map[string]any{
		"model":  p.model,
		"prompt": prompt,
		"stream": false,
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
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := httpClient.Do(httpReq)
	if err != nil {
		return Response{}, err
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return Response{}, fmt.Errorf("ollama error (%d): %s", resp.StatusCode, strings.TrimSpace(string(respBody)))
	}

	result := parseOllamaResponseText(respBody)
	if result == "" {
		return Response{}, fmt.Errorf("ollama returned empty response")
	}
	return Response{Text: result}, nil
}

func parseOllamaResponseText(respBody []byte) string {
	var parsed struct {
		Response string `json:"response"`
	}
	if err := json.Unmarshal(respBody, &parsed); err == nil {
		if strings.TrimSpace(parsed.Response) != "" {
			return parsed.Response
		}
	}

	var generic map[string]any
	if err := json.Unmarshal(respBody, &generic); err == nil {
		if value, ok := generic["response"].(string); ok && strings.TrimSpace(value) != "" {
			return value
		}
	}

	if loose := extractJSONStringFieldLoose(respBody, "response"); loose != "" {
		return loose
	}
	return ""
}
