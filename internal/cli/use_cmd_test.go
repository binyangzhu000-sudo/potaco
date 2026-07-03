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

func TestUseCommandExists(t *testing.T) {
	found := false
	for _, cmd := range rootCmd.Commands() {
		if cmd.Use == "use" || strings.HasPrefix(cmd.Use, "use ") {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("root command should have 'use' subcommand")
	}
}

func TestUseSwitchesProvider(t *testing.T) {
	resetRootCmdFlags(t)
	resetAuthAddFlags(t)
	resetUseCmdFlags(t)
	t.Cleanup(func() { resetUseCmdFlags(t) })
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)
	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetErr(&buf)

	// Add two providers
	rootCmd.SetArgs([]string{"auth", "add", "openai", "--api-key", "sk-1", "--force"})
	rootCmd.Execute()
	resetAuthAddFlags(t)
	resetRootCmdFlags(t)
	resetUseCmdFlags(t)
	rootCmd.SetOut(&buf)
	rootCmd.SetErr(&buf)

	rootCmd.SetArgs([]string{"auth", "add", "fal", "--api-key", "fal-1", "--force"})
	rootCmd.Execute()
	resetAuthAddFlags(t)
	resetRootCmdFlags(t)
	resetUseCmdFlags(t)
	rootCmd.SetOut(&buf)
	rootCmd.SetErr(&buf)

	// Use openai
	rootCmd.SetArgs([]string{"use", "openai"})
	err := rootCmd.Execute()
	if err != nil {
		t.Fatalf("use openai: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "openai") {
		t.Errorf("output should mention openai, got: %q", output)
	}
}

func TestUseWithModel(t *testing.T) {
	trustHTTPBaseURLs(t)
	resetRootCmdFlags(t)
	resetAuthAddFlags(t)
	resetUseCmdFlags(t)
	t.Cleanup(func() { resetUseCmdFlags(t) })
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)
	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetErr(&buf)

	rootCmd.SetArgs([]string{"auth", "add", "openai", "--api-key", "sk-1", "--force"})
	rootCmd.Execute()
	resetAuthAddFlags(t)
	resetRootCmdFlags(t)
	resetUseCmdFlags(t)
	rootCmd.SetOut(&buf)
	rootCmd.SetErr(&buf)

	providerSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]any{
				{"id": "gpt-image-2", "owned_by": "openai"},
			},
		})
	}))
	defer providerSrv.Close()
	mgr, err := auth.New()
	if err != nil {
		t.Fatalf("init auth: %v", err)
	}
	cfg, err := mgr.LoadConfig()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	pc := cfg.Providers["openai"]
	pc.BaseURL = providerSrv.URL
	cfg.Providers["openai"] = pc
	if err := config.SaveMultiProvider(config.DefaultConfigPath(), cfg); err != nil {
		t.Fatalf("save config: %v", err)
	}

	rootCmd.SetArgs([]string{"use", "openai", "--model", "gpt-image-2"})
	err = rootCmd.Execute()
	if err != nil {
		t.Fatalf("use with model: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "gpt-image-2") {
		t.Errorf("output should mention model, got: %q", output)
	}
}

func TestUseReplicateWithModelSkipsDiscoveryFailure(t *testing.T) {
	resetRootCmdFlags(t)
	resetAuthAddFlags(t)
	resetUseCmdFlags(t)
	t.Cleanup(func() { resetUseCmdFlags(t) })
	t.Setenv("HOME", t.TempDir())
	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetErr(&buf)

	rootCmd.SetArgs([]string{"auth", "add", "replicate", "--api-key", "r8-test", "--force"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("auth add replicate: %v", err)
	}
	resetAuthAddFlags(t)
	resetRootCmdFlags(t)
	resetUseCmdFlags(t)
	rootCmd.SetOut(&buf)
	rootCmd.SetErr(&buf)

	rootCmd.SetArgs([]string{"use", "replicate", "--model", "owner/model"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("use replicate with model: %v", err)
	}

	mgr, err := auth.New()
	if err != nil {
		t.Fatalf("init auth: %v", err)
	}
	cfg, err := mgr.LoadConfig()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	if cfg.ActiveProvider != "replicate" || cfg.ActiveModel != "owner/model" {
		t.Fatalf("active = %q/%q, want replicate/owner/model", cfg.ActiveProvider, cfg.ActiveModel)
	}
}

func TestUseNoArgs(t *testing.T) {
	resetRootCmdFlags(t)
	resetAuthAddFlags(t)
	resetUseCmdFlags(t)
	t.Cleanup(func() { resetUseCmdFlags(t) })
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)
	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetErr(&buf)

	rootCmd.SetArgs([]string{"use"})
	err := rootCmd.Execute()
	if err == nil {
		t.Fatal("use without args should error in non-interactive mode")
	}
}

func TestUseUnknownProvider(t *testing.T) {
	resetRootCmdFlags(t)
	resetAuthAddFlags(t)
	resetUseCmdFlags(t)
	t.Cleanup(func() { resetUseCmdFlags(t) })
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)
	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetErr(&buf)

	rootCmd.SetArgs([]string{"use", "nonexistent"})
	err := rootCmd.Execute()
	if err == nil {
		t.Fatal("use with unknown provider should error")
	}
}

func TestUseWithModelRejectsUnknownModelNonInteractive(t *testing.T) {
	trustHTTPBaseURLs(t)
	resetRootCmdFlags(t)
	resetAuthAddFlags(t)
	resetUseCmdFlags(t)
	t.Cleanup(func() { resetUseCmdFlags(t) })
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)
	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetErr(&buf)

	mgr, err := auth.New()
	if err != nil {
		t.Fatalf("init auth: %v", err)
	}
	if err := mgr.AddProvider("openai", "openai", "sk-test"); err != nil {
		t.Fatalf("add provider: %v", err)
	}

	providerSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]any{
				{"id": "gpt-image-2", "owned_by": "openai"},
			},
		})
	}))
	defer providerSrv.Close()
	cfg, err := mgr.LoadConfig()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	pc := cfg.Providers["openai"]
	pc.BaseURL = providerSrv.URL
	cfg.Providers["openai"] = pc
	if err := config.SaveMultiProvider(config.DefaultConfigPath(), cfg); err != nil {
		t.Fatalf("save config: %v", err)
	}

	rootCmd.SetArgs([]string{"use", "openai", "--model", "missing-model", "--non-interactive"})
	err = rootCmd.Execute()
	if err == nil {
		t.Fatal("expected error for missing model")
	}
	if !strings.Contains(err.Error(), "missing-model") {
		t.Fatalf("error = %v, want missing model name", err)
	}
	_, model, err := mgr.GetActiveProvider()
	if err != nil {
		t.Fatalf("get active provider: %v", err)
	}
	if model == "missing-model" {
		t.Fatal("missing model should not be persisted")
	}
}

func resetUseCmdFlags(t *testing.T) {
	t.Helper()
	for _, name := range []string{"model"} {
		flag := useCmd.Flags().Lookup(name)
		if flag == nil {
			continue
		}
		if err := flag.Value.Set(flag.DefValue); err != nil {
			t.Fatalf("reset %s flag: %v", name, err)
		}
		flag.Changed = false
	}
}
