package replicate

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/ncxton/potaco/internal/adapter"
)

var maxResponseBytes int64 = 128 << 20

type predictionResponse struct {
	Status string `json:"status"`
	Error  any    `json:"error"`
	Output any    `json:"output"`
	URLs   struct {
		Get string `json:"get"`
	} `json:"urls"`
}

func parseResponse(resp *http.Response) (*adapter.GenerateResponse, error) {
	pred, err := parsePrediction(resp)
	if err != nil {
		return nil, err
	}
	return predictionToGenerateResponse(pred)
}

func parsePrediction(resp *http.Response) (*predictionResponse, error) {
	respBody, err := readLimitedBody(resp.Body, maxResponseBytes, "provider response")
	if err != nil {
		return nil, err
	}

	if resp.StatusCode >= http.StatusBadRequest {
		message := parseErrorMessage(respBody)
		if message != "" {
			return nil, fmt.Errorf("API error (HTTP %d): %s", resp.StatusCode, message)
		}
		return nil, fmt.Errorf("API error (HTTP %d): %s", resp.StatusCode, string(respBody))
	}

	var pred predictionResponse
	if err := json.Unmarshal(respBody, &pred); err != nil {
		return nil, fmt.Errorf("parse response: %w", err)
	}
	return &pred, nil
}

func predictionToGenerateResponse(pred *predictionResponse) (*adapter.GenerateResponse, error) {
	if pred.Error != nil {
		return nil, fmt.Errorf("prediction failed: %v", pred.Error)
	}
	switch pred.Status {
	case "failed", "canceled":
		return nil, fmt.Errorf("prediction %s", pred.Status)
	}

	var urls []string
	collectOutputStrings(pred.Output, &urls)
	imgResp := &adapter.GenerateResponse{}
	for _, url := range urls {
		imgResp.Data = append(imgResp.Data, adapter.ImageData{URL: url})
	}
	if len(imgResp.Data) == 0 {
		return nil, fmt.Errorf("prediction returned no image output")
	}
	return imgResp, nil
}

func isIncompletePrediction(pred *predictionResponse) bool {
	switch pred.Status {
	case "starting", "processing":
		return pred.URLs.Get != ""
	default:
		return false
	}
}

func parseErrorMessage(respBody []byte) string {
	var errResp struct {
		Detail string `json:"detail"`
		Error  any    `json:"error"`
	}
	if err := json.Unmarshal(respBody, &errResp); err != nil {
		return ""
	}
	if errResp.Detail != "" {
		return errResp.Detail
	}
	if errResp.Error != nil {
		return fmt.Sprint(errResp.Error)
	}
	return ""
}

func collectOutputStrings(value any, out *[]string) {
	switch v := value.(type) {
	case string:
		*out = append(*out, v)
	case []any:
		for _, item := range v {
			collectOutputStrings(item, out)
		}
	}
}

func readLimitedBody(r io.Reader, limit int64, label string) ([]byte, error) {
	limited := io.LimitReader(r, limit+1)
	data, err := io.ReadAll(limited)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", label, err)
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("%s too large: limit is %d bytes", label, limit)
	}
	return data, nil
}
