package redact

import "regexp"

var (
	privateKeyBlockRe = regexp.MustCompile(`(?s)-----BEGIN [A-Z ]*PRIVATE KEY-----.*?-----END [A-Z ]*PRIVATE KEY-----`)
	openAIKeyRe       = regexp.MustCompile(`\bsk-[A-Za-z0-9_-]{20,}\b`)
	anthropicKeyRe    = regexp.MustCompile(`\bsk-ant-[A-Za-z0-9_-]{20,}\b`)
	githubTokenRe     = regexp.MustCompile(`\bgh[pousr]_[A-Za-z0-9]{20,}\b`)
	genericSecretRe   = regexp.MustCompile(`(?i)\b(api[_-]?key|token|secret|password)\b\s*([:=])\s*([^\s"']+)`)
)

func Text(input string) string {
	if input == "" {
		return ""
	}
	out := input
	out = privateKeyBlockRe.ReplaceAllString(out, "[REDACTED_PRIVATE_KEY]")
	out = openAIKeyRe.ReplaceAllString(out, "[REDACTED_OPENAI_KEY]")
	out = anthropicKeyRe.ReplaceAllString(out, "[REDACTED_ANTHROPIC_KEY]")
	out = githubTokenRe.ReplaceAllString(out, "[REDACTED_GITHUB_TOKEN]")
	out = genericSecretRe.ReplaceAllString(out, "$1 $2 [REDACTED]")
	return out
}
