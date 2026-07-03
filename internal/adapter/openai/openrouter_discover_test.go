package openai

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/ncxton/potaco/internal/adapter"
)

var openRouterCatalogServer *httptest.Server

func TestMain(m *testing.M) {
	openRouterCatalogServer = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]any{
				openRouterCatalogModel("openai/gpt-image-2"),
			},
		})
	}))
	os.Setenv("POTACO_OPENROUTER_MODELS_URL", openRouterCatalogServer.URL+"/models?output_modalities=image")
	code := m.Run()
	openRouterCatalogServer.Close()
	os.Exit(code)
}

func TestDiscoverModelsUsesOpenRouterImageCatalogForAnyBaseURL(t *testing.T) {
	openRouterSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/models" {
			t.Errorf("openrouter path = %q, want /api/v1/models", r.URL.Path)
		}
		if r.URL.Query().Get("output_modalities") != "image" {
			t.Errorf("output_modalities = %q, want image", r.URL.Query().Get("output_modalities"))
		}
		if auth := r.Header.Get("Authorization"); auth != "" {
			t.Errorf("OpenRouter Authorization header = %q, want empty", auth)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]any{
				{
					"id":   "test-provider/image-model",
					"name": "Image Model",
					"architecture": map[string]any{
						"output_modalities": []string{"image"},
					},
				},
			},
		})
	}))
	defer openRouterSrv.Close()
	t.Setenv("POTACO_OPENROUTER_MODELS_URL", openRouterSrv.URL+"/api/v1/models?output_modalities=image")

	providerSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/models" {
			t.Errorf("provider path = %q, want /v1/models", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]any{
				{"id": "image-model", "owned_by": "test-provider"},
				{"id": "text-model", "owned_by": "test-provider"},
			},
		})
	}))
	defer providerSrv.Close()

	a := New("sk-test", adapter.AdapterOpts{BaseURL: providerSrv.URL})
	models, err := a.DiscoverModels(context.Background())
	if err != nil {
		t.Fatalf("DiscoverModels error: %v", err)
	}
	if len(models) != 1 {
		t.Fatalf("models len = %d, want 1", len(models))
	}
	if models[0].ID != "image-model" {
		t.Fatalf("model ID = %q, want image-model", models[0].ID)
	}
	if models[0].DisplayName != "Image Model" {
		t.Fatalf("model display name = %q, want Image Model", models[0].DisplayName)
	}
}

func TestDiscoverModelsDoesNotCallOpenRouterAfterProviderError(t *testing.T) {
	openRouterCalls := setOpenRouterCatalogTrap(t)
	providerSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer providerSrv.Close()

	a := New("sk-test", adapter.AdapterOpts{BaseURL: providerSrv.URL})
	_, err := a.DiscoverModels(context.Background())
	if err == nil {
		t.Fatal("DiscoverModels should return error on provider failure")
	}
	if *openRouterCalls != 0 {
		t.Fatalf("OpenRouter catalog calls = %d, want 0 after provider failure", *openRouterCalls)
	}
}

func TestDiscoverModelsDoesNotCallOpenRouterAfterProviderMalformedJSON(t *testing.T) {
	openRouterCalls := setOpenRouterCatalogTrap(t)
	providerSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("not-json"))
	}))
	defer providerSrv.Close()

	a := New("sk-test", adapter.AdapterOpts{BaseURL: providerSrv.URL})
	_, err := a.DiscoverModels(context.Background())
	if err == nil {
		t.Fatal("DiscoverModels should return error on malformed provider JSON")
	}
	if *openRouterCalls != 0 {
		t.Fatalf("OpenRouter catalog calls = %d, want 0 after provider decode failure", *openRouterCalls)
	}
}

func setOpenRouterCatalogTrap(t *testing.T) *int {
	t.Helper()
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(srv.Close)
	t.Setenv("POTACO_OPENROUTER_MODELS_URL", srv.URL+"/models?output_modalities=image")
	return &calls
}

func openRouterCatalogModel(id string) map[string]any {
	return map[string]any{
		"id": id,
		"architecture": map[string]any{
			"output_modalities": []string{"image"},
		},
	}
}
