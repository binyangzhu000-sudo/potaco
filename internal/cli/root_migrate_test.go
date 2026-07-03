package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/ncxton/potaco/internal/config"
	"github.com/ncxton/potaco/internal/tui"
)

const legacyCustomProviderConfigYAML = `
active_provider: custom
providers:
  custom:
    base_url: https://api.example.com/v1
    model: gpt-image-1
    retries: 2
    timeout: 120
`

func TestRootCommandMigratesConfigOnStartup(t *testing.T) {
	resetRootCmdFlags(t)
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)
	t.Cleanup(func() { tui.SetNonInteractive(false) })

	configPath := filepath.Join(tmpHome, ".potaco", "config.yaml")
	if err := os.MkdirAll(filepath.Dir(configPath), 0700); err != nil {
		t.Fatalf("mkdir config dir: %v", err)
	}
	if err := os.WriteFile(configPath, []byte(legacyCustomProviderConfigYAML), 0600); err != nil {
		t.Fatalf("write config: %v", err)
	}

	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetErr(&buf)
	rootCmd.SetArgs([]string{})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("Execute: %v", err)
	}

	loaded, err := config.LoadMultiProvider(configPath)
	if err != nil {
		t.Fatalf("LoadMultiProvider: %v", err)
	}
	if loaded.SchemaVersion != config.CurrentSchemaVersion {
		t.Fatalf("SchemaVersion = %d, want %d", loaded.SchemaVersion, config.CurrentSchemaVersion)
	}
	if got := loaded.Providers["custom"].Type; got != "openai" {
		t.Fatalf("custom Type = %q, want openai", got)
	}
}
