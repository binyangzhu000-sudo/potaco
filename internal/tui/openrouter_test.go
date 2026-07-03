package tui

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

var openRouterCatalogServer *httptest.Server

func TestMain(m *testing.M) {
	openRouterCatalogServer = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]any{
				openRouterCatalogModel("openai/gpt-image-2"),
				openRouterCatalogModel("openrouter/image-model"),
			},
		})
	}))
	os.Setenv("POTACO_OPENROUTER_MODELS_URL", openRouterCatalogServer.URL+"/models?output_modalities=image")
	code := m.Run()
	openRouterCatalogServer.Close()
	os.Exit(code)
}

func openRouterCatalogModel(id string) map[string]any {
	return map[string]any{
		"id": id,
		"architecture": map[string]any{
			"output_modalities": []string{"image"},
		},
	}
}
