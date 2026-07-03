package replicate

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ncxton/potaco/internal/adapter"
)

func TestReplicateAdapterName(t *testing.T) {
	ad := New("test-key", adapter.AdapterOpts{})
	if ad.Name() != "replicate" {
		t.Fatalf("Name() = %q, want replicate", ad.Name())
	}
}

func TestReplicateAuthHeader(t *testing.T) {
	ad := New("test-key", adapter.AdapterOpts{})
	if got := ad.AuthHeader("test-key"); got != "Bearer test-key" {
		t.Fatalf("AuthHeader() = %q, want Bearer test-key", got)
	}
}

func TestReplicateRegisteredInRegistry(t *testing.T) {
	_, err := adapter.Get("replicate", "test-key", adapter.AdapterOpts{})
	if err != nil {
		t.Fatalf("adapter.Get(\"replicate\") failed: %v", err)
	}
}

func TestReplicateGenerate(t *testing.T) {
	var gotPath string
	var gotBody struct {
		Input map[string]any `json:"input"`
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		if r.Method != http.MethodPost {
			t.Fatalf("method = %s, want POST", r.Method)
		}
		if auth := r.Header.Get("Authorization"); auth != "Bearer test-key" {
			t.Fatalf("auth = %q, want Bearer test-key", auth)
		}
		if prefer := r.Header.Get("Prefer"); prefer != "wait" {
			t.Fatalf("Prefer = %q, want wait", prefer)
		}
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Fatalf("decode request body: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]any{
			"output": []string{"https://replicate.delivery/result.png"},
		}); err != nil {
			t.Fatalf("write response: %v", err)
		}
	}))
	defer srv.Close()

	ad := New("test-key", adapter.AdapterOpts{BaseURL: srv.URL + "/v1"})
	resp, err := ad.Generate(context.Background(), adapter.GenerateRequest{
		Prompt:         "a cat",
		Model:          "black-forest-labs/flux-schnell",
		N:              2,
		Size:           "1024x1024",
		Seed:           42,
		GuidanceScale:  3.5,
		NegativePrompt: "low quality",
		ExtraParams: map[string]any{
			"output_format": "png",
		},
	})
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if gotPath != "/v1/models/black-forest-labs/flux-schnell/predictions" {
		t.Fatalf("path = %q, want model predictions path", gotPath)
	}
	if gotBody.Input["prompt"] != "a cat" {
		t.Fatalf("input prompt = %v, want a cat", gotBody.Input["prompt"])
	}
	if gotBody.Input["num_outputs"] != float64(2) {
		t.Fatalf("input num_outputs = %v, want 2", gotBody.Input["num_outputs"])
	}
	if gotBody.Input["aspect_ratio"] != "1:1" {
		t.Fatalf("input aspect_ratio = %v, want 1:1", gotBody.Input["aspect_ratio"])
	}
	if gotBody.Input["output_format"] != "png" {
		t.Fatalf("input output_format = %v, want png", gotBody.Input["output_format"])
	}
	if len(resp.Data) != 1 || resp.Data[0].URL != "https://replicate.delivery/result.png" {
		t.Fatalf("response data = %#v, want Replicate output URL", resp.Data)
	}
}

func TestReplicateGeneratePollsIncompletePrediction(t *testing.T) {
	getCalls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/v1/models/black-forest-labs/flux-schnell/predictions":
			if err := json.NewEncoder(w).Encode(map[string]any{
				"id":     "pred-1",
				"status": "processing",
				"urls": map[string]any{
					"get": "http://" + r.Host + "/v1/predictions/pred-1",
				},
			}); err != nil {
				t.Fatalf("write create response: %v", err)
			}
		case "/v1/predictions/pred-1":
			getCalls++
			if err := json.NewEncoder(w).Encode(map[string]any{
				"id":     "pred-1",
				"status": "succeeded",
				"output": "https://replicate.delivery/polled.png",
			}); err != nil {
				t.Fatalf("write get response: %v", err)
			}
		default:
			t.Fatalf("unexpected path %q", r.URL.Path)
		}
	}))
	defer srv.Close()

	ad := New("test-key", adapter.AdapterOpts{BaseURL: srv.URL + "/v1"}).(*Adapter)
	ad.SetBackoff(func(int) time.Duration { return time.Millisecond })
	ad.SetSleep(func(context.Context, time.Duration) {})

	resp, err := ad.Generate(context.Background(), adapter.GenerateRequest{
		Prompt: "a cat",
		Model:  "black-forest-labs/flux-schnell",
	})
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if getCalls != 1 {
		t.Fatalf("poll calls = %d, want 1", getCalls)
	}
	if len(resp.Data) != 1 || resp.Data[0].URL != "https://replicate.delivery/polled.png" {
		t.Fatalf("response data = %#v, want polled output", resp.Data)
	}
}

func TestReplicateGenerateRequiresOwnerModel(t *testing.T) {
	ad := New("test-key", adapter.AdapterOpts{})
	_, err := ad.Generate(context.Background(), adapter.GenerateRequest{
		Prompt: "a cat",
		Model:  "flux-schnell",
	})
	if err == nil {
		t.Fatal("expected owner/model error")
	}
	if !strings.Contains(err.Error(), "owner/model") {
		t.Fatalf("error = %v, want owner/model", err)
	}
}

func TestReplicateDiscoverModelsUnsupported(t *testing.T) {
	ad := New("test-key", adapter.AdapterOpts{})
	_, err := ad.DiscoverModels(context.Background())
	if err != adapter.ErrDiscoveryFailed {
		t.Fatalf("DiscoverModels error = %v, want ErrDiscoveryFailed", err)
	}
}

func TestReplicateEditNotSupported(t *testing.T) {
	ad := New("test-key", adapter.AdapterOpts{})
	_, err := ad.Edit(context.Background(), adapter.EditRequest{Prompt: "test"})
	if err != adapter.ErrEditNotSupported {
		t.Fatalf("Edit error = %v, want ErrEditNotSupported", err)
	}
}
