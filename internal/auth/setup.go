package auth

import (
	"fmt"

	"github.com/ncxton/potaco/internal/config"
	"github.com/ncxton/potaco/internal/credential"
)

type ProviderSetup struct {
	ProviderName string
	ProviderType string
	APIKey       string
	BaseURL      string
	ModelID      string
	ModelConfig  config.ModelConfig
}

func (m *AuthManager) AddProviderSetup(setup ProviderSetup) error {
	provider := setup.ProviderName
	providerType := setup.ProviderType
	previous, previousErr := m.store.GetCredential(provider)
	hadPrevious := previousErr == nil
	if err := m.store.Set(provider, setup.APIKey); err != nil {
		return fmt.Errorf("store credential: %w", err)
	}

	cfg, err := m.LoadConfig()
	if err != nil {
		m.rollbackCredential(provider, previous, hadPrevious)
		return fmt.Errorf("load config: %w", err)
	}
	if cfg.Providers == nil {
		cfg.Providers = make(map[string]config.ProviderConfig)
	}

	pc := cfg.Providers[provider]
	if providerType == "" {
		providerType = config.ResolveProviderType(provider, pc)
	}
	pc.Type = providerType
	if pc.Retries == 0 {
		pc.Retries = 2
	}
	if pc.Timeout == 0 {
		pc.Timeout = 120
	}
	if setup.BaseURL != "" {
		pc.BaseURL = setup.BaseURL
	}
	if setup.ModelID != "" {
		pc.Model = setup.ModelID
		if pc.Models == nil {
			pc.Models = make(map[string]config.ModelConfig)
		}
		pc.Models[setup.ModelID] = setup.ModelConfig
	}
	cfg.Providers[provider] = pc
	cfg.ActiveProvider = provider
	cfg.ActiveModel = pc.Model

	if err := m.saveConfig(cfg); err != nil {
		m.rollbackCredential(provider, previous, hadPrevious)
		return err
	}
	return nil
}

func (m *AuthManager) rollbackCredential(provider string, previous credential.ProviderCredential, hadPrevious bool) {
	if hadPrevious {
		_ = m.store.SetCredential(provider, previous)
		return
	}
	_ = m.store.Remove(provider)
}
