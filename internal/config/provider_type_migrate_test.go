package config

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestMigrateConfigFileRewritesOpenAICompatibleTypes(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	content := []byte(`
schema_version: 1
active_provider: openrouter
providers:
  openrouter:
    type: openai-compatible
    base_url: https://openrouter.ai/api/v1
    model: openai/gpt-image-2
`)
	if err := os.WriteFile(path, content, 0600); err != nil {
		t.Fatalf("write config: %v", err)
	}
	now := func() time.Time { return time.Date(2026, 7, 2, 23, 55, 0, 0, time.UTC) }

	changed, _, err := MigrateConfigFile(path, now)
	if err != nil {
		t.Fatalf("MigrateConfigFile: %v", err)
	}
	if !changed {
		t.Fatal("changed = false, want true")
	}

	loaded, err := LoadMultiProvider(path)
	if err != nil {
		t.Fatalf("LoadMultiProvider: %v", err)
	}
	if got := loaded.Providers["openrouter"].Type; got != "openai" {
		t.Fatalf("openrouter Type = %q, want openai", got)
	}
}

func TestMigrateConfigFileRewritesCurrentSchemaOpenAICompatibleTypes(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	content := []byte(fmt.Sprintf(`
schema_version: %d
active_provider: openrouter
providers:
  openrouter:
    type: openai-compatible
    base_url: https://openrouter.ai/api/v1
    model: openai/gpt-image-2
`, CurrentSchemaVersion))
	if err := os.WriteFile(path, content, 0600); err != nil {
		t.Fatalf("write config: %v", err)
	}
	now := func() time.Time { return time.Date(2026, 7, 2, 23, 58, 0, 0, time.UTC) }

	changed, _, err := MigrateConfigFile(path, now)
	if err != nil {
		t.Fatalf("MigrateConfigFile: %v", err)
	}
	if !changed {
		t.Fatal("changed = false, want true")
	}

	loaded, err := LoadMultiProvider(path)
	if err != nil {
		t.Fatalf("LoadMultiProvider: %v", err)
	}
	if loaded.SchemaVersion != CurrentSchemaVersion {
		t.Fatalf("SchemaVersion = %d, want %d", loaded.SchemaVersion, CurrentSchemaVersion)
	}
	if got := loaded.Providers["openrouter"].Type; got != "openai" {
		t.Fatalf("openrouter Type = %q, want openai", got)
	}
}

func TestMigrateConfigFileRewritesVercelToOpenAICompatibleAlias(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	content := []byte(fmt.Sprintf(`
schema_version: %d
active_provider: vercel
providers:
  vercel:
    type: vercel
    model: openai/gpt-image-2
`, CurrentSchemaVersion))
	if err := os.WriteFile(path, content, 0600); err != nil {
		t.Fatalf("write config: %v", err)
	}
	now := func() time.Time { return time.Date(2026, 7, 3, 10, 0, 0, 0, time.UTC) }

	changed, _, err := MigrateConfigFile(path, now)
	if err != nil {
		t.Fatalf("MigrateConfigFile: %v", err)
	}
	if !changed {
		t.Fatal("changed = false, want true")
	}

	loaded, err := LoadMultiProvider(path)
	if err != nil {
		t.Fatalf("LoadMultiProvider: %v", err)
	}
	pc := loaded.Providers["vercel"]
	if pc.Type != "openai" {
		t.Fatalf("vercel Type = %q, want openai", pc.Type)
	}
	if pc.BaseURL != "https://ai-gateway.vercel.sh/v1" {
		t.Fatalf("vercel BaseURL = %q, want Vercel AI Gateway URL", pc.BaseURL)
	}
}
