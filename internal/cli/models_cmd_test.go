package cli

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestModelsListActiveProvider(t *testing.T) {
	trustHTTPBaseURLs(t)
	resetModelsCmdFlags(t)
	t.Cleanup(func() { resetModelsCmdFlags(t) })
	setupAuthProviderForProvider(t, "openai", "sk-test", "gpt-image-2")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/models" {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]any{
				"data": []map[string]any{
					{"id": "gpt-image-2", "owned_by": "openai"},
					{"id": "text-embedding-3", "owned_by": "openai"},
				},
			})
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetArgs([]string{"models", "list", "--base-url", srv.URL})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("Execute: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "gpt-image-2") {
		t.Errorf("models list should list gpt-image-2, got: %s", output)
	}
	if strings.Contains(output, "text-embedding-3") {
		t.Errorf("models list should not list non-image models, got: %s", output)
	}
}

func TestModelsListJSON(t *testing.T) {
	trustHTTPBaseURLs(t)
	resetModelsCmdFlags(t)
	t.Cleanup(func() { resetModelsCmdFlags(t) })
	setupAuthProviderForProvider(t, "openai", "sk-test", "gpt-image-2")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]any{
				{"id": "gpt-image-2", "owned_by": "openai"},
			},
		})
	}))
	defer srv.Close()

	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetArgs([]string{"models", "list", "--json", "--base-url", srv.URL})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("Execute: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "\"id\":") {
		t.Errorf("JSON models should contain id field, got: %s", output)
	}
	if !strings.Contains(output, "gpt-image-2") {
		t.Errorf("JSON models should contain gpt-image-2, got: %s", output)
	}
	if strings.Contains(output, "params") {
		t.Errorf("JSON models should not contain params, got: %s", output)
	}
	for _, field := range []string{"supports_gen", "supports_edit", "capabilities"} {
		if strings.Contains(output, field) {
			t.Errorf("JSON models should not expose discovered capability field %q, got: %s", field, output)
		}
	}
}

func TestModelsNonInteractiveFallback(t *testing.T) {
	trustHTTPBaseURLs(t)
	resetModelsCmdFlags(t)
	t.Cleanup(func() { resetModelsCmdFlags(t) })
	setupAuthProviderForProvider(t, "openai", "sk-test", "gpt-image-2")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]any{
				{"id": "gpt-image-2", "owned_by": "openai"},
			},
		})
	}))
	defer srv.Close()

	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetArgs([]string{"models", "--base-url", srv.URL})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("Execute: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "gpt-image-2") {
		t.Errorf("models should print discovered image models, got: %s", output)
	}
	if !strings.Contains(output, "DISPLAY NAME") {
		t.Errorf("models should print text table, got: %s", output)
	}
	if strings.Contains(output, "CAPABILITIES") || strings.Contains(output, "[edit]") {
		t.Errorf("models text should not expose discovered capabilities, got: %s", output)
	}
}

func TestModelsJSONNonInteractive(t *testing.T) {
	trustHTTPBaseURLs(t)
	resetModelsCmdFlags(t)
	t.Cleanup(func() { resetModelsCmdFlags(t) })
	setupAuthProviderForProvider(t, "openai", "sk-test", "gpt-image-2")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]any{
				{"id": "gpt-image-2", "owned_by": "openai"},
			},
		})
	}))
	defer srv.Close()

	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetArgs([]string{"models", "--json", "--base-url", srv.URL})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("Execute: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "\"id\":") {
		t.Errorf("JSON models should contain id field, got: %s", output)
	}
	if strings.Contains(output, "MODEL ID") {
		t.Errorf("models --json should not print text table, got: %s", output)
	}
}

func TestModelsNoActiveProvider(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	resetRootCmdFlags(t)
	resetModelsCmdFlags(t)
	t.Cleanup(func() { resetModelsCmdFlags(t) })

	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetArgs([]string{"models"})
	err := rootCmd.Execute()
	if err == nil {
		t.Fatal("expected error for no active provider")
	}
	if !strings.Contains(err.Error(), "no active provider") {
		t.Errorf("error should mention no active provider, got: %v", err)
	}
}

func TestModelsListNoActiveProvider(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	resetRootCmdFlags(t)
	resetModelsCmdFlags(t)
	t.Cleanup(func() { resetModelsCmdFlags(t) })

	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetArgs([]string{"models", "list"})
	err := rootCmd.Execute()
	if err == nil {
		t.Fatal("expected error for no active provider")
	}
	if !strings.Contains(err.Error(), "no active provider") {
		t.Errorf("error should mention no active provider, got: %v", err)
	}
}
