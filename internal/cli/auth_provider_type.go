package cli

import (
	"fmt"
	"os"

	"github.com/ncxton/potaco/internal/config"
	"github.com/spf13/cobra"
)

func resolveAuthProviderType(providerName, providerType string, cfg *config.MultiProviderConfig) (string, error) {
	if providerType != "" {
		if isAllowedAuthProviderType(providerType) {
			return providerType, nil
		}
		return "", fmt.Errorf("unknown provider type: %s", providerType)
	}
	if cfg != nil {
		if pc, ok := cfg.Providers[providerName]; ok && pc.Type != "" {
			return config.ResolveProviderType(providerName, pc), nil
		}
	}
	if providerName == "custom" {
		return "openai", nil
	}
	if isKnownProvider(providerName, nil) {
		return providerName, nil
	}
	return "", fmt.Errorf("provider type required for %q: use --type openai, fal, or replicate", providerName)
}

func isAllowedAuthProviderType(providerType string) bool {
	switch providerType {
	case "openai", "fal", "replicate":
		return true
	default:
		return false
	}
}

func shouldPersistAuthBaseURL(cmd *cobra.Command, baseURL string) bool {
	if baseURL == "" {
		return false
	}
	return cmd.Flags().Changed("base-url") || os.Getenv("POTACO_BASE_URL") != ""
}
