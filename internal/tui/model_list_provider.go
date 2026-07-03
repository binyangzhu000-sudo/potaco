package tui

import (
	"fmt"

	"github.com/ncxton/potaco/internal/auth"
	"github.com/ncxton/potaco/internal/config"
)

type modelListRequest struct {
	ProviderName string
	APIKey       string
	BaseURL      string
}

type resolvedModelListProvider struct {
	Name         string
	APIKey       string
	BaseURL      string
	ProviderType string
}

func resolveModelListProvider(mgr *auth.AuthManager, req modelListRequest) (resolvedModelListProvider, error) {
	providerName := req.ProviderName
	if providerName == "" {
		activeProvider, _, err := mgr.GetActiveProvider()
		if err != nil || activeProvider == "" {
			return resolvedModelListProvider{}, fmt.Errorf("no active provider. Use 'potaco auth add <provider>' to connect one")
		}
		providerName = activeProvider
	}

	apiKey := req.APIKey
	if apiKey == "" {
		key, err := mgr.GetAPIKey(providerName)
		if err != nil {
			return resolvedModelListProvider{}, fmt.Errorf("provider %q is not connected. Use 'potaco auth add %s' first", providerName, providerName)
		}
		apiKey = key
	}

	baseURL := req.BaseURL
	pc := config.ProviderConfig{}
	cfg, _ := mgr.LoadConfig()
	if cfg != nil {
		if configured, ok := cfg.Providers[providerName]; ok {
			pc = configured
			if baseURL == "" && configured.BaseURL != "" {
				baseURL = configured.BaseURL
			}
		}
	}

	providerType := config.ResolveProviderType(providerName, pc)
	baseURL, err := normalizeTrustedModelListBaseURL(baseURL)
	if err != nil {
		return resolvedModelListProvider{}, err
	}
	if config.ProviderRequiresBaseURL(providerName, providerType) && baseURL == "" {
		return resolvedModelListProvider{}, fmt.Errorf("base URL required for provider %s", providerName)
	}

	return resolvedModelListProvider{
		Name:         providerName,
		APIKey:       apiKey,
		BaseURL:      baseURL,
		ProviderType: providerType,
	}, nil
}

func normalizeTrustedModelListBaseURL(baseURL string) (string, error) {
	if baseURL == "" {
		return "", nil
	}
	normalized, err := config.NormalizeBaseURL(baseURL)
	if err != nil {
		return "", err
	}
	if !config.BaseURLIsInsecureHTTP(normalized) {
		return normalized, nil
	}
	trusted, err := confirmInsecureBaseURL(normalized)
	if err != nil {
		return "", err
	}
	if !trusted {
		printCancelled()
		return "", errCancelled
	}
	return normalized, nil
}
