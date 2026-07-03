package cli

import (
	"strings"
	"testing"

	"github.com/ncxton/potaco/internal/config"
)

func TestAuthAddCustomNamedProviderRejectsOpenAICompatibleType(t *testing.T) {
	newAuthTest(t)
	rootCmd.SetArgs([]string{
		"auth", "add", "openrouter",
		"--type", "openai-compatible",
		"--api-key", "sk-test",
		"--base-url", "https://openrouter.ai/api/v1",
		"--force",
		"--non-interactive",
	})

	err := rootCmd.Execute()
	if err == nil {
		t.Fatal("expected error for openai-compatible provider type")
	}
	if !strings.Contains(err.Error(), "unknown provider type: openai-compatible") {
		t.Fatalf("error = %v, want openai-compatible type rejection", err)
	}
}

func TestResolveAuthProviderTypeNormalizesLegacyOpenAICompatible(t *testing.T) {
	cfg := &config.MultiProviderConfig{
		Providers: map[string]config.ProviderConfig{
			"openrouter": {Type: "openai-compatible"},
		},
	}

	providerType, err := resolveAuthProviderType("openrouter", "", cfg)
	if err != nil {
		t.Fatalf("resolve provider type: %v", err)
	}
	if providerType != "openai" {
		t.Fatalf("provider type = %q, want openai", providerType)
	}
}
