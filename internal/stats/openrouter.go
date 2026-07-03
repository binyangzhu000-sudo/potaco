package stats

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"time"
)

const defaultOpenRouterModelsURL = "https://openrouter.ai/api/v1/models?output_modalities=image"

func FetchOpenRouterPrices(ctx context.Context, client *http.Client) (map[string]Price, error) {
	if client == nil {
		client = &http.Client{Timeout: 3 * time.Second}
	}
	url := defaultOpenRouterModelsURL
	if override := os.Getenv("POTACO_OPENROUTER_MODELS_URL"); override != "" {
		url = override
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("create OpenRouter pricing request: %w", err)
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch OpenRouter pricing: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("fetch OpenRouter pricing failed (HTTP %d)", resp.StatusCode)
	}

	var result struct {
		Data []struct {
			ID      string `json:"id"`
			Name    string `json:"name"`
			Pricing struct {
				Request string `json:"request"`
				Image   string `json:"image"`
			} `json:"pricing"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode OpenRouter pricing: %w", err)
	}
	prices := make(map[string]Price, len(result.Data))
	for _, model := range result.Data {
		if model.ID == "" {
			continue
		}
		prices[model.ID] = Price{
			ID:         model.ID,
			Name:       model.Name,
			RequestUSD: parsePrice(model.Pricing.Request),
			ImageUSD:   parsePrice(model.Pricing.Image),
		}
	}
	return prices, nil
}

func parsePrice(value string) float64 {
	n, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return 0
	}
	return n
}
