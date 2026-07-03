package replicate

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/ncxton/potaco/internal/adapter"
)

func (a *Adapter) Generate(ctx context.Context, req adapter.GenerateRequest) (result *adapter.GenerateResponse, err error) {
	if err := validateModelID(req.Model); err != nil {
		return nil, err
	}
	body := map[string]any{
		"input": a.buildInput(req),
	}
	bodyJSON, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, a.generateURL(req.Model), bytes.NewReader(bodyJSON))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", a.AuthHeader(a.apiKey))
	httpReq.Header.Set("Prefer", "wait")

	resp, err := a.doWithRetry(ctx, httpReq)
	if err != nil {
		return nil, err
	}
	defer func() {
		if closeErr := resp.Body.Close(); closeErr != nil && err == nil {
			err = fmt.Errorf("close response body: %w", closeErr)
		}
	}()

	pred, err := parsePrediction(resp)
	if err != nil {
		return nil, err
	}
	if isIncompletePrediction(pred) {
		return a.pollPrediction(ctx, pred.URLs.Get)
	}
	return predictionToGenerateResponse(pred)
}

func validateModelID(modelID string) error {
	owner, name, ok := strings.Cut(modelID, "/")
	if !ok || owner == "" || name == "" || strings.Contains(name, "/") {
		return fmt.Errorf("replicate model must use owner/model format, got %q", modelID)
	}
	return nil
}

func (a *Adapter) buildInput(req adapter.GenerateRequest) map[string]any {
	input := map[string]any{
		"prompt": req.Prompt,
	}
	if req.N > 0 {
		input["num_outputs"] = req.N
	}
	if req.Size != "" {
		if aspectRatio := sizeToAspectRatio(req.Size); aspectRatio != "" {
			input["aspect_ratio"] = aspectRatio
		} else {
			input["image_size"] = req.Size
		}
	}
	if req.Seed != 0 {
		input["seed"] = req.Seed
	}
	if req.GuidanceScale != 0 {
		input["guidance_scale"] = req.GuidanceScale
	}
	if req.NegativePrompt != "" {
		input["negative_prompt"] = req.NegativePrompt
	}
	for key, value := range req.ExtraParams {
		input[key] = value
	}
	return input
}

func (a *Adapter) pollPrediction(ctx context.Context, getURL string) (*adapter.GenerateResponse, error) {
	for attempt := 0; attempt <= a.retries; attempt++ {
		if attempt > 0 {
			if err := a.sleepBeforeRetry(ctx, a.backoffOrDefault(attempt-1)); err != nil {
				return nil, err
			}
		}
		httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, getURL, nil)
		if err != nil {
			return nil, fmt.Errorf("create prediction poll request: %w", err)
		}
		httpReq.Header.Set("Authorization", a.AuthHeader(a.apiKey))

		resp, err := a.http.Do(httpReq)
		if err != nil {
			return nil, fmt.Errorf("poll prediction: %w", err)
		}
		pred, parseErr := parsePrediction(resp)
		closeErr := resp.Body.Close()
		if closeErr != nil {
			return nil, fmt.Errorf("close response body: %w", closeErr)
		}
		if parseErr != nil {
			return nil, parseErr
		}
		if isIncompletePrediction(pred) {
			continue
		}
		return predictionToGenerateResponse(pred)
	}
	return nil, fmt.Errorf("prediction did not complete after %d polls", a.retries+1)
}

func sizeToAspectRatio(size string) string {
	switch size {
	case "1024x1024":
		return "1:1"
	case "1024x1792":
		return "9:16"
	case "1792x1024":
		return "16:9"
	default:
		return ""
	}
}
