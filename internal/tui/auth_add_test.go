package tui

import (
	"io"
	"os"
	"strings"
	"testing"

	"github.com/ncxton/potaco/internal/adapter"
	"github.com/ncxton/potaco/internal/auth"
)

func TestRunAuthAddUnknownProvider(t *testing.T) {
	err := RunAuthAdd("nonexistent-provider")
	if err == nil {
		t.Fatal("RunAuthAdd with unknown provider should return an error")
	}
}

func TestRunAuthAddEmptyProvider(t *testing.T) {
	err := RunAuthAdd("")
	if err == nil {
		t.Fatal("RunAuthAdd with empty provider should return an error")
	}
}

func TestRunAuthAddCustomRequiresBaseURL(t *testing.T) {
	err := RunAuthAdd("custom")
	if err == nil {
		t.Fatal("RunAuthAdd with custom provider should require a base URL")
	}
}

func TestAuthAddRequiresBaseURLForAliases(t *testing.T) {
	tests := []struct {
		name         string
		providerName string
		providerType string
		want         bool
	}{
		{name: "custom", providerName: "custom", providerType: "openai", want: true},
		{name: "openai alias", providerName: "staging-openai", providerType: "openai", want: true},
		{name: "fal alias", providerName: "staging-fal", providerType: "fal", want: true},
		{name: "replicate alias", providerName: "staging-replicate", providerType: "replicate", want: true},
		{name: "openai built-in", providerName: "openai", providerType: "openai", want: false},
		{name: "fal built-in", providerName: "fal", providerType: "fal", want: false},
		{name: "replicate built-in", providerName: "replicate", providerType: "replicate", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := authAddRequiresBaseURL(tt.providerName, tt.providerType); got != tt.want {
				t.Fatalf("authAddRequiresBaseURL(%q, %q) = %v, want %v", tt.providerName, tt.providerType, got, tt.want)
			}
		})
	}
}

func TestEnsureProviderTypeReturnsOpenAIForCustomProvider(t *testing.T) {
	providerType, err := ensureProviderType("custom")
	if err != nil {
		t.Fatalf("ensureProviderType: %v", err)
	}
	if providerType != "openai" {
		t.Fatalf("provider type = %q, want openai", providerType)
	}
}

func TestPromptModelCancelsWhenNoModels(t *testing.T) {
	oldStdout := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	os.Stdout = w
	t.Cleanup(func() { os.Stdout = oldStdout })

	selected, err := promptModel("openai", []adapter.Model{})
	if closeErr := w.Close(); closeErr != nil {
		t.Fatalf("close writer: %v", closeErr)
	}
	out, readErr := io.ReadAll(r)
	if readErr != nil {
		t.Fatalf("read output: %v", readErr)
	}
	if err == nil {
		t.Fatal("promptModel should cancel when no image models are available")
	}
	if !isCancelled(err) {
		t.Fatalf("promptModel error = %v, want cancelled", err)
	}
	if selected.ID != "" {
		t.Fatalf("model ID = %q, want empty", selected.ID)
	}
	if !strings.Contains(string(out), " Unable to find any image generation models.") {
		t.Fatalf("empty discovery output = %q, want unable message", string(out))
	}
}

func TestRunAuthAddFallsBackToManualModelWhenDiscoveryFails(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	oldInputPrompt := runInputPrompt
	oldConfirmPrompt := runConfirmPrompt
	defer func() {
		runInputPrompt = oldInputPrompt
		runConfirmPrompt = oldConfirmPrompt
	}()

	runInputPrompt = func(label, placeholder string, secret bool) (string, error) {
		switch {
		case strings.Contains(label, "base URL"):
			return "", nil
		case strings.Contains(label, "API key"):
			return "r8_test", nil
		case strings.Contains(label, "model"):
			return "black-forest-labs/flux-schnell", nil
		default:
			return "", nil
		}
	}
	runConfirmPrompt = func(label string) (bool, error) {
		if strings.Contains(label, "add anyway") {
			t.Fatalf("RunAuthAdd should not ask whether to add after verification failure; prompt = %q", label)
		}
		if strings.Contains(label, "edit images") {
			return true, nil
		}
		return false, nil
	}

	err := RunAuthAdd("replicate")
	if err != nil {
		t.Fatalf("RunAuthAdd replicate: %v", err)
	}

	mgr, err := auth.New()
	if err != nil {
		t.Fatalf("init auth: %v", err)
	}
	cfg, err := mgr.LoadConfig()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	pc, ok := cfg.Providers["replicate"]
	if !ok {
		t.Fatal("replicate provider should be configured")
	}
	if pc.Model != "black-forest-labs/flux-schnell" {
		t.Fatalf("model = %q, want black-forest-labs/flux-schnell", pc.Model)
	}
}

func TestAddProviderStoresProviderTypeAndBaseURL(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	err := addProvider(
		"openrouter",
		"openai",
		"sk-test",
		"https://openrouter.ai/api/v1",
		"openrouter/image-model",
		true,
	)
	if err != nil {
		t.Fatalf("addProvider: %v", err)
	}

	mgr, err := auth.New()
	if err != nil {
		t.Fatalf("init auth: %v", err)
	}
	cfg, err := mgr.LoadConfig()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	pc, ok := cfg.Providers["openrouter"]
	if !ok {
		t.Fatal("openrouter provider should be configured")
	}
	if pc.Type != "openai" {
		t.Fatalf("provider type = %q, want openai", pc.Type)
	}
	if pc.BaseURL != "https://openrouter.ai/api/v1" {
		t.Fatalf("base URL = %q, want https://openrouter.ai/api/v1", pc.BaseURL)
	}
	if cfg.ActiveModel != "openrouter/image-model" {
		t.Fatalf("active model = %q, want openrouter/image-model", cfg.ActiveModel)
	}
	if !pc.Models["openrouter/image-model"].Edit {
		t.Fatal("model edit capability = false, want true")
	}
}
