package redact

import (
	"strings"
	"testing"
)

func TestTextRedactsKnownSecrets(t *testing.T) {
	in := "OPENAI_API_KEY=sk-abcdefghijklmnopqrstuvwxyz123456\npassword: hunter2\nghp_abcdefghijklmnopqrstuvwxyz1234"
	out := Text(in)
	if strings.Contains(out, "sk-abcdefghijklmnopqrstuvwxyz123456") {
		t.Fatalf("expected openai key redacted")
	}
	if strings.Contains(strings.ToLower(out), "hunter2") {
		t.Fatalf("expected password redacted")
	}
	if strings.Contains(out, "ghp_abcdefghijklmnopqrstuvwxyz1234") {
		t.Fatalf("expected github token redacted")
	}
}

func TestTextRedactsPrivateKeyBlock(t *testing.T) {
	in := "-----BEGIN PRIVATE KEY-----\nabc\n-----END PRIVATE KEY-----"
	out := Text(in)
	if strings.Contains(out, "BEGIN PRIVATE KEY") {
		t.Fatalf("expected private key block redacted")
	}
}
