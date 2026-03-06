package workflow

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/hjun1052/xgit/internal/model"
	"github.com/hjun1052/xgit/internal/redact"
	"github.com/hjun1052/xgit/internal/ui"
)

func generateWithRetry(ctx context.Context, provider model.Provider, req model.Request) (model.Response, error) {
	const maxAttempts = 3
	const minPromptChars = 2000

	currentReq := req
	var lastErr error
	startedAt := time.Now()
	attemptsMade := 0

	for attempt := 1; attempt <= maxAttempts; attempt++ {
		attemptsMade = attempt
		if debugEnabled() {
			fmt.Fprintf(os.Stderr, "[debug] model attempt %d/%d provider=%s user_prompt_chars=%d\n", attempt, maxAttempts, provider.Name(), len(currentReq.UserPrompt))
		}
		if spinnerDisabled() {
			progressf("Thinking with %s (attempt %d/%d)...", provider.Name(), attempt, maxAttempts)
		}
		stopSpinner := startSpinner(fmt.Sprintf("Thinking with %s (attempt %d/%d)", provider.Name(), attempt, maxAttempts))
		attemptStart := time.Now()
		reqForProvider := currentReq
		if promptRedactionEnabled() {
			reqForProvider.SystemPrompt = redact.Text(reqForProvider.SystemPrompt)
			reqForProvider.UserPrompt = redact.Text(reqForProvider.UserPrompt)
		}
		resp, err := provider.Generate(ctx, reqForProvider)
		stopSpinner()
		elapsed := time.Since(attemptStart).Round(time.Millisecond)
		if err == nil {
			return resp, nil
		}
		lastErr = err
		if attempt == maxAttempts || !isRetryableProviderError(err) {
			break
		}

		if isPromptTooLargeError(err) {
			if shrunkReq, ok := shrinkRequestForRetry(currentReq, minPromptChars); ok {
				before := len(currentReq.UserPrompt)
				after := len(shrunkReq.UserPrompt)
				currentReq = shrunkReq
				fmt.Fprintf(os.Stderr, "%s model request failed (attempt %d/%d, %s): %v; reducing prompt size (%d -> %d chars) and retrying\n", ui.WarningErr("[warn]"), attempt, maxAttempts, elapsed, err, before, after)
			} else {
				fmt.Fprintf(os.Stderr, "%s model request failed (attempt %d/%d, %s): %v; prompt too small to reduce further\n", ui.WarningErr("[warn]"), attempt, maxAttempts, elapsed, err)
			}
		}

		delay := time.Duration(attempt) * 500 * time.Millisecond
		if !isPromptTooLargeError(err) {
			fmt.Fprintf(os.Stderr, "%s model request failed (attempt %d/%d, %s): %v; retrying in %s\n", ui.WarningErr("[warn]"), attempt, maxAttempts, elapsed, err, delay)
		}
		select {
		case <-ctx.Done():
			return model.Response{}, ctx.Err()
		case <-time.After(delay):
		}
	}
	total := time.Since(startedAt).Round(time.Millisecond)
	if lastErr == nil {
		lastErr = fmt.Errorf("unknown model error")
	}
	return model.Response{}, fmt.Errorf("%s request failed after %d attempt(s) in %s: %w", provider.Name(), attemptsMade, total, lastErr)
}

func isRetryableProviderError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	retryableTokens := []string{
		"429",
		"rate limit",
		"timeout",
		"timed out",
		"deadline exceeded",
		"context deadline exceeded",
		"temporarily",
		"service unavailable",
		"connection reset",
		"connection refused",
		"unexpected eof",
		"eof",
		"signal: killed",
		"resource exhausted",
		"token limit",
		"unexpected end of json input",
		"invalid character",
		"cannot unmarshal",
		"502",
		"503",
		"504",
	}
	for _, token := range retryableTokens {
		if strings.Contains(msg, token) {
			return true
		}
	}
	return false
}

func isPromptTooLargeError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	tokens := []string{
		"context length",
		"maximum context",
		"too many tokens",
		"prompt too long",
		"input too long",
		"input is too large",
		"request too large",
		"token limit",
		"413",
	}
	for _, token := range tokens {
		if strings.Contains(msg, token) {
			return true
		}
	}
	return false
}

func shrinkRequestForRetry(req model.Request, minUserPromptChars int) (model.Request, bool) {
	user := strings.TrimSpace(req.UserPrompt)
	if len(user) <= minUserPromptChars {
		return req, false
	}

	target := int(float64(len(user)) * 0.65)
	if target < minUserPromptChars {
		target = minUserPromptChars
	}
	next := req
	next.UserPrompt = truncateMiddle(user, target)
	return next, next.UserPrompt != req.UserPrompt
}

func truncateMiddle(s string, max int) string {
	if max <= 0 || len(s) <= max {
		return s
	}
	marker := "\n...[truncated]...\n"
	if max <= len(marker) {
		return s[:max]
	}
	remain := max - len(marker)
	head := int(float64(remain) * 0.7)
	if head < 1 {
		head = 1
	}
	tail := remain - head
	if tail < 1 {
		tail = 1
		head = remain - tail
	}
	return s[:head] + marker + s[len(s)-tail:]
}

func debugEnabled() bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv("XGIT_DEBUG")))
	return v == "1" || v == "true" || v == "yes" || v == "on"
}
