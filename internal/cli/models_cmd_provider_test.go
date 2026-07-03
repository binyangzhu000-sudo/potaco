package cli

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ncxton/potaco/internal/auth"
	"github.com/ncxton/potaco/internal/config"
)

func TestModelsSpecificProvider(t *testing.T) {
	trustHTTPBaseURLs(t)
	resetRootCmdFlags(t)
	resetAuthAddFlags(t)
	t.Setenv("HOME", t.TempDir())
	t.Setenv("POTACO_API_KEY", "")
	t.Setenv("POTACO_BASE_URL", "")
	t.Setenv("POTACO_PROVIDER", "")
	t.Setenv("POTACO_MODEL", "")

	var setupBuf bytes.Buffer
	rootCmd.SetOut(&setupBuf)
	rootCmd.SetErr(&setupBuf)

	rootCmd.SetArgs([]string{"auth", "add", "openai", "--api-key", "sk-openai", "--force", "--model", "gpt-image-2"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("setup auth add openai: %v", err)
	}
	resetAuthAddFlags(t)
	resetRootCmdFlags(t)

	rootCmd.SetArgs([]string{"auth", "add", "fal", "--api-key", "fal-key", "--force", "--model", "fal-ai/flux/dev"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("setup auth add fal: %v", err)
	}
	resetAuthAddFlags(t)
	resetRootCmdFlags(t)
	resetModelsCmdFlags(t)
	t.Cleanup(func() { resetModelsCmdFlags(t) })

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/models" {
			t.Errorf("path = %q, want /v1/models", r.URL.Path)
		}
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
	rootCmd.SetArgs([]string{"models", "openai", "--base-url", srv.URL})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("Execute: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "gpt-image-2") {
		t.Errorf("models openai should list openai models, got: %s", output)
	}
}

func TestModelsListSpecificProvider(t *testing.T) {
	trustHTTPBaseURLs(t)
	resetRootCmdFlags(t)
	resetAuthAddFlags(t)
	t.Setenv("HOME", t.TempDir())
	t.Setenv("POTACO_API_KEY", "")
	t.Setenv("POTACO_BASE_URL", "")
	t.Setenv("POTACO_PROVIDER", "")
	t.Setenv("POTACO_MODEL", "")

	var setupBuf bytes.Buffer
	rootCmd.SetOut(&setupBuf)
	rootCmd.SetErr(&setupBuf)

	rootCmd.SetArgs([]string{"auth", "add", "openai", "--api-key", "sk-openai", "--force", "--model", "gpt-image-2"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("setup auth add openai: %v", err)
	}
	resetAuthAddFlags(t)
	resetRootCmdFlags(t)

	rootCmd.SetArgs([]string{"auth", "add", "fal", "--api-key", "fal-key", "--force", "--model", "fal-ai/flux/dev"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("setup auth add fal: %v", err)
	}
	resetAuthAddFlags(t)
	resetRootCmdFlags(t)
	resetModelsCmdFlags(t)
	t.Cleanup(func() { resetModelsCmdFlags(t) })

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/models" {
			t.Errorf("path = %q, want /v1/models", r.URL.Path)
		}
		authHeader := r.Header.Get("Authorization")
		if authHeader != "Bearer sk-openai" {
			t.Errorf("Authorization = %q, want Bearer sk-openai", authHeader)
		}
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
	rootCmd.SetArgs([]string{"models", "list", "openai", "--base-url", srv.URL})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("Execute: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "gpt-image-2") {
		t.Errorf("models list openai should list openai models, got: %s", output)
	}
}

func TestModelsListWithApiKeyOverride(t *testing.T) {
	trustHTTPBaseURLs(t)
	setupAuthProviderForProvider(t, "openai", "sk-stored", "gpt-image-2")
	resetModelsCmdFlags(t)
	t.Cleanup(func() { resetModelsCmdFlags(t) })

	var gotAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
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
	rootCmd.SetArgs([]string{"models", "list", "--api-key", "sk-override", "--base-url", srv.URL})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("Execute: %v", err)
	}

	if gotAuth != "Bearer sk-override" {
		t.Errorf("Authorization header = %q, want Bearer sk-override", gotAuth)
	}
}

func TestModelsListUsesBaseURLFromConfig(t *testing.T) {
	trustHTTPBaseURLs(t)
	t.Setenv("HOME", t.TempDir())
	resetRootCmdFlags(t)
	resetAuthAddFlags(t)

	mgr, err := auth.New()
	if err != nil {
		t.Fatalf("init auth: %v", err)
	}
	if err := mgr.Add("openai", "sk-test"); err != nil {
		t.Fatalf("add provider: %v", err)
	}
	if err := mgr.SetBaseURL("openai", "https://config.example.com/v1"); err != nil {
		t.Fatalf("set base url: %v", err)
	}

	var gotURL string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotURL = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]any{
				{"id": "gpt-image-2", "owned_by": "openai"},
			},
		})
	}))
	defer srv.Close()

	cfg, err := mgr.LoadConfig()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	pc := cfg.Providers["openai"]
	pc.BaseURL = srv.URL
	cfg.Providers["openai"] = pc
	if err := config.SaveMultiProvider(config.DefaultConfigPath(), cfg); err != nil {
		t.Fatalf("save config: %v", err)
	}

	resetRootCmdFlags(t)
	resetModelsCmdFlags(t)
	t.Cleanup(func() { resetModelsCmdFlags(t) })

	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetArgs([]string{"models", "list"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("Execute: %v", err)
	}

	if gotURL != "/v1/models" {
		t.Errorf("request path = %q, want /v1/models", gotURL)
	}
	if !strings.Contains(buf.String(), "gpt-image-2") {
		t.Errorf("output should list gpt-image-2, got: %s", buf.String())
	}
}

func TestModelsListAliasWithBuiltInTypeRequiresBaseURL(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	resetRootCmdFlags(t)
	resetModelsCmdFlags(t)
	t.Cleanup(func() { resetModelsCmdFlags(t) })

	mgr, err := auth.New()
	if err != nil {
		t.Fatalf("init auth: %v", err)
	}
	if err := mgr.AddProvider("openrouter", "openai", "sk-test"); err != nil {
		t.Fatalf("add provider: %v", err)
	}

	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetArgs([]string{"models", "list", "openrouter"})
	err = rootCmd.Execute()
	if err == nil {
		t.Fatal("expected error for missing alias base URL")
	}
	if !strings.Contains(err.Error(), "base URL") {
		t.Fatalf("error = %v, want base URL", err)
	}
}
