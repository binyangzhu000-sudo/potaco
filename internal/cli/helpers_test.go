package cli

import (
	"reflect"
	"testing"

	"github.com/ncxton/potaco/internal/adapter"
)

func TestAllProvidersRegistered(t *testing.T) {
	names := adapter.List()
	want := []string{"custom", "fal", "openai", "replicate"}
	if len(names) != len(want) {
		t.Fatalf("registered providers = %v, want %v", names, want)
	}
	for _, w := range want {
		found := false
		for _, n := range names {
			if n == w {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("provider %q not registered, got %v", w, names)
		}
	}
}

func TestReplicatePresetExists(t *testing.T) {
	preset, ok := getProviderPreset("replicate")
	if !ok {
		t.Fatal("replicate preset not found")
	}
	if preset.BaseURL == "" {
		t.Error("replicate preset BaseURL should not be empty")
	}
}

func TestAtlasCloudPresetUsesOpenAICompatibleBaseURL(t *testing.T) {
	preset, ok := getProviderPreset("atlascloud")
	if !ok {
		t.Fatal("atlascloud preset not found")
	}
	if preset.BaseURL != "https://api.atlascloud.ai/v1" {
		t.Fatalf("atlascloud preset BaseURL = %q, want https://api.atlascloud.ai/v1", preset.BaseURL)
	}
	if got := displayProviderName("atlascloud"); got != "Atlas Cloud" {
		t.Fatalf("displayProviderName(atlascloud) = %q, want Atlas Cloud", got)
	}
}

func TestProviderPresetHasNoDefaultModel(t *testing.T) {
	typ := reflect.TypeOf(providerPreset{})
	if _, ok := typ.FieldByName("DefaultModel"); ok {
		t.Error("providerPreset should not have a DefaultModel field")
	}
	if _, ok := typ.FieldByName("BaseURL"); !ok {
		t.Error("providerPreset should have a BaseURL field")
	}
}

func TestProviderPresetsNoCustomEntry(t *testing.T) {
	if _, ok := getProviderPreset("custom"); ok {
		t.Error("custom should not have a preset entry")
	}
}

func TestProviderPresetsOnlyKnownProviders(t *testing.T) {
	want := map[string]bool{
		"atlascloud": true,
		"openai":     true,
		"fal":        true,
		"replicate":  true,
	}
	for name := range providerPresets {
		if !want[name] {
			t.Errorf("unexpected preset entry for %q", name)
		}
	}
	if len(providerPresets) != len(want) {
		t.Errorf("preset count = %d, want %d", len(providerPresets), len(want))
	}
}
