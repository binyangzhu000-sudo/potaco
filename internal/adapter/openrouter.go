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

type OpenRouterModel struct {
	ID          string
	DisplayName string
}

func OpenRouterImageModelIDs(ctx context.Context, client *http.Client) (map[string]bool, error) {
	names, err := OpenRouterImageModelNames(ctx, client)
	if err != nil {
		return nil, err
	}
	models := make(map[string]bool, len(names))
	for id := range names {
		models[id] = true
	}
	return models, nil
}

func OpenRouterImageModelNames(ctx context.Context, client *http.Client) (map[string]string, error) {
	catalog, err := OpenRouterImageModels(ctx, client)
	if err != nil {
		return nil, err
	}
	models := make(map[string]string, len(catalog)*2)
	for _, m := range catalog {
		displayName := m.DisplayName
		if displayName == "" {
			displayName = m.ID
		}
		models[m.ID] = displayName
		models[SuffixModelID(m.ID)] = displayName
	}
	if len(models) == 0 {
		return nil, ErrDiscoveryFailed
	}
	return models, nil
}

func OpenRouterImageModels(ctx context.Context, client *http.Client) ([]OpenRouterModel, error) {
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
			Name         string `json:"name"`
			Architecture struct {
				OutputModalities []string `json:"output_modalities"`
			} `json:"architecture"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode OpenRouter models response: %w", err)
	}

	models := make([]OpenRouterModel, 0, len(result.Data))
	for _, m := range result.Data {
		if m.ID == "" || !openRouterModelOutputsImage(m.Architecture.OutputModalities) {
			continue
		}
		models = append(models, OpenRouterModel{ID: m.ID, DisplayName: m.Name})
	}
	if len(models) == 0 {
		return nil, ErrDiscoveryFailed
	}
	return models, nil
}

func BestOpenRouterImageModelMatch(modelID string, models []OpenRouterModel) (OpenRouterModel, bool) {
	query := strings.ToLower(modelID)
	querySuffix := strings.ToLower(SuffixModelID(modelID))
	best := OpenRouterModel{}
	bestScore := 0
	for _, model := range models {
		id := strings.ToLower(model.ID)
		suffix := strings.ToLower(SuffixModelID(model.ID))
		score := modelMatchScore(query, querySuffix, id, suffix)
		if score > bestScore {
			best = model
			bestScore = score
		}
	}
	return best, bestScore >= 60
}

func modelMatchScore(query, querySuffix, id, suffix string) int {
	switch {
	case query == id:
		return 100
	case query == suffix || querySuffix == suffix:
		return 95
	case strings.Contains(id, query) || strings.Contains(id, querySuffix):
		return 80
	case editDistance(querySuffix, suffix) <= 2:
		return 70
	default:
		return 0
	}
}

func editDistance(a, b string) int {
	if a == "" {
		return len(b)
	}
	if b == "" {
		return len(a)
	}
	prev := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		curr := make([]int, len(b)+1)
		curr[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 0
			if a[i-1] != b[j-1] {
				cost = 1
			}
			curr[j] = min(prev[j]+1, curr[j-1]+1, prev[j-1]+cost)
		}
		prev = curr
	}
	return prev[len(b)]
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
