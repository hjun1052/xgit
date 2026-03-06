package model

import (
	"testing"

	cfgpkg "github.com/hjun1052/xgit/internal/config"
)

func TestNewProvider_Ollama(t *testing.T) {
	cfg := cfgpkg.Default()
	p, err := NewProvider(cfg, "ollama")
	if err != nil {
		t.Fatalf("expected ollama provider, got err: %v", err)
	}
	if p.Name() != "ollama" {
		t.Fatalf("unexpected provider: %s", p.Name())
	}
}

func TestNewProvider_Mock(t *testing.T) {
	cfg := cfgpkg.Default()
	p, err := NewProvider(cfg, "mock")
	if err != nil {
		t.Fatalf("expected mock provider, got err: %v", err)
	}
	if p.Name() != "mock" {
		t.Fatalf("unexpected provider: %s", p.Name())
	}
}
