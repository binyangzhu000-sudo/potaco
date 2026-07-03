package adapter

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"strings"
)

const defaultOpenRouterModelsURL = "https://openrouter.ai/api/v1/models?output_modalities=image"

func OpenRouterImageModelIDs(ctx context.Context, client *http.Client) (map[string]bool, error) {
	url := defaultOpenRouterModelsURL
	if override := testOpenRouterModelsURL(); override != "" {
		url = override
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("create OpenRouter models request: %w", err)
	}

	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("discover OpenRouter image models: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("discover OpenRouter image models failed (HTTP %d)", resp.StatusCode)
	}

	var result struct {
		Data []struct {
			ID           string `json:"id"`
			Architecture struct {
				OutputModalities []string `json:"output_modalities"`
			} `json:"architecture"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode OpenRouter models response: %w", err)
	}

	models := make(map[string]bool, len(result.Data)*2)
	for _, m := range result.Data {
		if m.ID == "" || !openRouterModelOutputsImage(m.Architecture.OutputModalities) {
			continue
		}
		models[m.ID] = true
		models[SuffixModelID(m.ID)] = true
	}
	if len(models) == 0 {
		return nil, ErrDiscoveryFailed
	}
	return models, nil
}

func openRouterModelOutputsImage(modalities []string) bool {
	for _, modality := range modalities {
		if modality == "image" {
			return true
		}
	}
	return false
}

func SuffixModelID(modelID string) string {
	if idx := strings.LastIndex(modelID, "/"); idx >= 0 {
		return modelID[idx+1:]
	}
	return modelID
}

func testOpenRouterModelsURL() string {
	if flag.Lookup("test.v") == nil {
		return ""
	}
	return os.Getenv("POTACO_OPENROUTER_MODELS_URL")
}
