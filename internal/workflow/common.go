package workflow

import (
	"context"

	cfgpkg "github.com/hjun1052/xgit/internal/config"
	"github.com/hjun1052/xgit/internal/model"
)

type RuntimeOptions struct {
	Provider string
	Model    string
}

func loadProvider(_ context.Context, cfg *cfgpkg.Config, runtime RuntimeOptions) (model.Provider, error) {
	setPromptRedactionEnabled(cfg.PromptRedaction)

	effectiveProvider := runtime.Provider
	if effectiveProvider == "" {
		effectiveProvider = cfg.DefaultProvider
	}

	cfgCopy := *cfg
	if cfg.Providers != nil {
		cfgCopy.Providers = make(map[string]cfgpkg.ProviderConfig, len(cfg.Providers))
		for key, value := range cfg.Providers {
			cfgCopy.Providers[key] = value
		}
	}
	cfgCopy.DefaultProvider = effectiveProvider
	if runtime.Model != "" {
		cfgCopy.DefaultModel = runtime.Model
		pc := cfgCopy.Provider(effectiveProvider)
		pc.Model = runtime.Model
		cfgCopy.SetProvider(effectiveProvider, pc)
	}

	return model.NewProvider(&cfgCopy, effectiveProvider)
}
