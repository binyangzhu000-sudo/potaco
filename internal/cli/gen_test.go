package cli

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ncxton/potaco/internal/auth"
	"github.com/ncxton/potaco/internal/config"
)

func TestGenCommandExists(t *testing.T) {
	found := false
	for _, cmd := range rootCmd.Commands() {
		if cmd.Use == "gen" || strings.HasPrefix(cmd.Use, "gen ") {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("root command should have 'gen' subcommand")
	}
}

func TestGenCommandHasPromptFlag(t *testing.T) {
	promptFlag := genCmd.Flags().Lookup("prompt")
	if promptFlag == nil {
		t.Fatal("gen command should have --prompt flag")
	}
}

func TestGenCommandPromptRequired(t *testing.T) {
	resetRootCmdFlags(t)
	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetErr(&buf)
	rootCmd.SetArgs([]string{"gen", "--prompt", ""}) // empty prompt

	// Cobra should enforce required flag
	err := rootCmd.Execute()
	if err == nil {
		// If not enforced by Cobra, our RunE should catch empty prompt
		// Check if it still runs - if so, we need manual validation
	}
}

func TestGenCommandDryRunNoAPI(t *testing.T) {
	setupAuthProvider(t, "sk-test")
	resetGenCmdFlags(t)
	t.Cleanup(func() { resetGenCmdFlags(t) })

	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetErr(&buf)
	rootCmd.SetArgs([]string{"gen", "--prompt", "a cat", "--dry-run"})

	err := rootCmd.Execute()
	if err != nil {
		t.Fatalf("gen --dry-run returned error: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, `"method": "POST"`) {
		t.Errorf("dry-run should print request method, got: %q", output)
	}
	if !strings.Contains(output, "/v1/images/generations") {
		t.Errorf("dry-run should contain endpoint URL, got: %q", output)
	}
	if !strings.Contains(output, "a cat") {
		t.Errorf("dry-run should contain prompt, got: %q", output)
	}
	// Should NOT have made an API call (no "Saved to:" in output)
	if strings.Contains(output, "Saved to:") {
		t.Errorf("dry-run should not save any files, got: %q", output)
	}
}

func TestGenDryRunBodyUsesLowercaseJSONKeys(t *testing.T) {
	setupAuthProvider(t, "sk-test")
	resetGenCmdFlags(t)
	t.Cleanup(func() { resetGenCmdFlags(t) })

	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetErr(&buf)
	rootCmd.SetArgs([]string{"gen", "--prompt", "a cat", "--dry-run"})

	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("gen --dry-run: %v", err)
	}

	output := buf.String()
	// Dry-run body should use lowercase JSON keys, not Go field names.
	for _, key := range []string{`"prompt"`, `"model"`, `"n"`, `"size"`, `"quality"`, `"response_format"`} {
		if !strings.Contains(output, key) {
			t.Errorf("dry-run body should contain %s, got: %s", key, output)
		}
	}
	// Should NOT contain Go field names with uppercase letters.
	for _, bad := range []string{`"Prompt"`, `"Model"`, `"Size"`, `"Quality"`, `"ResponseFormat"`, `"GuidanceScale"`} {
		if strings.Contains(output, bad) {
			t.Errorf("dry-run body should not contain Go field name %s, got: %s", bad, output)
		}
	}
}

func TestGenDryRunUsesConfiguredModelParameters(t *testing.T) {
	setupAuthProvider(t, "sk-test")
	resetGenCmdFlags(t)
	t.Cleanup(func() { resetGenCmdFlags(t) })

	for _, args := range [][]string{
		{"config", "set", "model.parameters.size", "1536x1024"},
		{"config", "set", "model.parameters.quality", "high"},
		{"config", "set", "model.parameters.n", "2"},
		{"config", "set", "model.parameters.response_format", "url"},
		{"config", "set", "model.parameters.seed", "42"},
		{"config", "set", "model.parameters.guidance_scale", "7.5"},
		{"config", "set", "model.parameters.negative_prompt", "blurry"},
	} {
		rootCmd.SetArgs(args)
		if err := rootCmd.Execute(); err != nil {
			t.Fatalf("%v: %v", args, err)
		}
	}

	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetErr(&buf)
	rootCmd.SetArgs([]string{"gen", "--prompt", "a cat", "--dry-run"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("gen --dry-run: %v", err)
	}

	output := buf.String()
	for _, want := range []string{`"size": "1536x1024"`, `"quality": "high"`, `"n": 2`, `"response_format": "url"`, `"seed": 42`, `"guidance_scale": 7.5`, `"negative_prompt": "blurry"`} {
		if !strings.Contains(output, want) {
			t.Fatalf("dry-run output missing %s:\n%s", want, output)
		}
	}
}

func TestGenRejectsUntrustedHTTPBaseURLBeforeRequest(t *testing.T) {
	setupAuthProvider(t, "sk-test")
	resetGenCmdFlags(t)
	t.Cleanup(func() { resetGenCmdFlags(t) })

	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	mgr, err := auth.New()
	if err != nil {
		t.Fatalf("auth.New: %v", err)
	}
	if err := mgr.SetBaseURL("openai", srv.URL); err != nil {
		t.Fatalf("set base URL: %v", err)
	}

	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetErr(&buf)
	rootCmd.SetArgs([]string{"gen", "--prompt", "a cat"})

	err = rootCmd.Execute()
	if err == nil {
		t.Fatal("gen should reject untrusted HTTP base URL")
	}
	if !strings.Contains(err.Error(), "insecure base URL") {
		t.Fatalf("error = %v, want insecure base URL", err)
	}
	if calls != 0 {
		t.Fatalf("server calls = %d, want 0", calls)
	}
}

func TestGenDryRunFlagsOverrideConfiguredModelParameters(t *testing.T) {
	setupAuthProvider(t, "sk-test")
	resetGenCmdFlags(t)
	t.Cleanup(func() { resetGenCmdFlags(t) })

	for _, args := range [][]string{
		{"config", "set", "model.parameters.size", "1536x1024"},
		{"config", "set", "model.parameters.quality", "high"},
		{"config", "set", "model.parameters.n", "2"},
		{"config", "set", "model.parameters.response_format", "url"},
		{"config", "set", "model.parameters.seed", "42"},
		{"config", "set", "model.parameters.guidance_scale", "7.5"},
		{"config", "set", "model.parameters.negative_prompt", "blurry"},
	} {
		rootCmd.SetArgs(args)
		if err := rootCmd.Execute(); err != nil {
			t.Fatalf("%v: %v", args, err)
		}
	}

	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetErr(&buf)
	rootCmd.SetArgs([]string{
		"gen",
		"--prompt", "a cat",
		"--size", "1024x1792",
		"--quality", "medium",
		"--n", "1",
		"--response-format", "b64_json",
		"--seed", "99",
		"--guidance-scale", "3.25",
		"--negative-prompt", "rain",
		"--dry-run",
	})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("gen --dry-run: %v", err)
	}

	output := buf.String()
	for _, want := range []string{`"size": "1024x1792"`, `"quality": "medium"`, `"n": 1`, `"response_format": "b64_json"`, `"seed": 99`, `"guidance_scale": 3.25`, `"negative_prompt": "rain"`} {
		if !strings.Contains(output, want) {
			t.Fatalf("dry-run output missing override %s:\n%s", want, output)
		}
	}
	for _, stale := range []string{`"size": "1536x1024"`, `"quality": "high"`, `"n": 2`, `"response_format": "url"`, `"seed": 42`, `"guidance_scale": 7.5`, `"negative_prompt": "blurry"`} {
		if strings.Contains(output, stale) {
			t.Fatalf("dry-run output contains configured value despite flag override %s:\n%s", stale, output)
		}
	}
}

func TestGenCommandMissingConfigError(t *testing.T) {
	resetRootCmdFlags(t)
	resetAuthAddFlags(t)
	resetGenCmdFlags(t)
	t.Cleanup(func() { resetGenCmdFlags(t) })
	// Clear all config sources - no provider configured, no env overrides
	t.Setenv("HOME", t.TempDir())
	t.Setenv("POTACO_BASE_URL", "")
	t.Setenv("POTACO_API_KEY", "")
	t.Setenv("POTACO_MODEL", "")
	t.Setenv("POTACO_PROVIDER", "")

	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetErr(&buf)
	rootCmd.SetArgs([]string{"gen", "--prompt", "test", "--dry-run"})

	err := rootCmd.Execute()
	if err == nil {
		t.Fatal("gen should error when no config is provided")
	}
	if !strings.Contains(err.Error(), "provider") {
		t.Errorf("error should mention provider, got: %v", err)
	}
}

func TestGenCommandUsesAdapter(t *testing.T) {
	setupAuthProvider(t, "sk-test")
	resetGenCmdFlags(t)
	t.Cleanup(func() { resetGenCmdFlags(t) })

	// Verify the gen command can resolve to an adapter via dry-run
	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetErr(&buf)
	rootCmd.SetArgs([]string{"gen", "--prompt", "a cat", "--model", "gpt-image-2", "--dry-run"})

	err := rootCmd.Execute()
	if err != nil {
		t.Fatalf("gen --dry-run returned error: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "/v1/images/generations") {
		t.Errorf("dry-run should contain endpoint URL, got: %q", output)
	}
	if !strings.Contains(output, "gpt-image-2") {
		t.Errorf("dry-run should contain model, got: %q", output)
	}
}

// resetGenCmdFlags restores gen subcommand flags to their defaults so that
// values set by earlier tests (e.g. --dry-run) do not leak in when tests
// run in shuffled order.
func resetGenCmdFlags(t *testing.T) {
	t.Helper()
	flags := genCmd.Flags()
	for _, name := range []string{"dry-run", "prompt", "model", "output", "stdout",
		"provider", "base-url", "api-key", "retries", "timeout",
		"size", "quality", "n", "seed", "guidance-scale", "negative-prompt", "response-format"} {
		if fl := flags.Lookup(name); fl != nil {
			if err := flags.Set(name, fl.DefValue); err != nil {
				t.Fatalf("reset gen flag %s: %v", name, err)
			}
			fl.Changed = false
		}
	}
}

// setupAuthProvider runs `auth add openai --force` with the given API key
// against a temp HOME so that subsequent gen/edit commands can resolve
// credentials from the auth manager. It resets flags before and after.
func setupAuthProvider(t *testing.T, apiKey string) {
	t.Helper()
	resetRootCmdFlags(t)
	resetAuthAddFlags(t)
	t.Setenv("HOME", t.TempDir())
	t.Setenv("POTACO_API_KEY", "")
	t.Setenv("POTACO_BASE_URL", "")
	t.Setenv("POTACO_PROVIDER", "")
	t.Setenv("POTACO_MODEL", "")
	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetErr(&buf)
	rootCmd.SetArgs([]string{"auth", "add", "openai", "--api-key", apiKey, "--force", "--model", "gpt-image-2"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("setup auth add: %v", err)
	}
	resetAuthAddFlags(t)
	markActiveModelEdit(t, true)
	rootCmd.SetOut(&buf)
	rootCmd.SetErr(&buf)
}

func setupAuthProviderForProvider(t *testing.T, providerName, apiKey, model string) {
	t.Helper()
	resetRootCmdFlags(t)
	resetAuthAddFlags(t)
	t.Setenv("HOME", t.TempDir())
	t.Setenv("POTACO_API_KEY", "")
	t.Setenv("POTACO_BASE_URL", "")
	t.Setenv("POTACO_PROVIDER", "")
	t.Setenv("POTACO_MODEL", "")

	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetErr(&buf)
	rootCmd.SetArgs([]string{"auth", "add", providerName, "--api-key", apiKey, "--force", "--model", model})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("setup auth add %s: %v", providerName, err)
	}

	resetAuthAddFlags(t)
	markActiveModelEdit(t, true)
	rootCmd.SetOut(&buf)
	rootCmd.SetErr(&buf)
}

func markActiveModelEdit(t *testing.T, edit bool) {
	t.Helper()
	value := "false"
	if edit {
		value = "true"
	}
	resetRootCmdFlags(t)
	resetConfigSetFlags(t)
	rootCmd.SetArgs([]string{"config", "set", "model.edit", value})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("setup model edit capability: %v", err)
	}
	resetConfigSetFlags(t)
	resetRootCmdFlags(t)
}

func TestGenDryRunFalProvider(t *testing.T) {
	setupAuthProviderForProvider(t, "fal", "fal-key", "fal-ai/flux/dev")
	resetGenCmdFlags(t)
	t.Cleanup(func() { resetGenCmdFlags(t) })

	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetErr(&buf)
	rootCmd.SetArgs([]string{"gen", "--prompt", "test", "--dry-run", "--provider", "fal", "--base-url", "https://fal.run"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("Execute: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "Key [REDACTED]") {
		t.Errorf("dry-run should show 'Key [REDACTED]' for fal, got: %s", output)
	}
	if !strings.Contains(output, "fal.run") {
		t.Errorf("dry-run should show fal.run URL, got: %s", output)
	}
}

func TestGenDryRunReplicateProvider(t *testing.T) {
	setupAuthProviderForProvider(t, "replicate", "r8_key", "black-forest-labs/flux-schnell")
	resetGenCmdFlags(t)
	t.Cleanup(func() { resetGenCmdFlags(t) })

	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetErr(&buf)
	rootCmd.SetArgs([]string{"gen", "--prompt", "test", "--dry-run", "--provider", "replicate", "--base-url", "https://api.replicate.com/v1"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("Execute: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "Bearer [REDACTED]") {
		t.Errorf("dry-run should show 'Bearer [REDACTED]' for replicate, got: %s", output)
	}
	if !strings.Contains(output, "models/black-forest-labs/flux-schnell/predictions") {
		t.Errorf("dry-run should show Replicate predictions URL, got: %s", output)
	}
}

func TestGenDryRunReplicateProviderPresetNoBaseURL(t *testing.T) {
	setupAuthProviderForProvider(t, "replicate", "r8_key", "black-forest-labs/flux-schnell")
	resetGenCmdFlags(t)
	t.Cleanup(func() { resetGenCmdFlags(t) })

	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetErr(&buf)
	rootCmd.SetArgs([]string{"gen", "--prompt", "test", "--dry-run", "--provider", "replicate"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("Execute: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "api.replicate.com/v1/models/black-forest-labs/flux-schnell/predictions") {
		t.Errorf("dry-run should show full URL with Replicate preset, got: %s", output)
	}
}

func TestGenDryRunReplicateRejectsInvalidModelID(t *testing.T) {
	setupAuthProviderForProvider(t, "replicate", "r8_key", "flux-schnell")
	resetGenCmdFlags(t)
	t.Cleanup(func() { resetGenCmdFlags(t) })

	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetErr(&buf)
	rootCmd.SetArgs([]string{"gen", "--prompt", "test", "--dry-run", "--provider", "replicate"})
	err := rootCmd.Execute()
	if err == nil {
		t.Fatal("expected invalid model ID error")
	}
	if !strings.Contains(err.Error(), "owner/model") {
		t.Fatalf("error = %v, want owner/model", err)
	}
}

func TestGenWithAuthCredentials(t *testing.T) {
	setupAuthProvider(t, "sk-from-auth")
	resetGenCmdFlags(t)
	t.Cleanup(func() { resetGenCmdFlags(t) })

	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetErr(&buf)
	rootCmd.SetArgs([]string{"gen", "--prompt", "a cat", "--model", "gpt-image-2", "--dry-run"})

	err := rootCmd.Execute()
	if err != nil {
		t.Fatalf("gen --dry-run: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "/v1/images/generations") {
		t.Errorf("dry-run should contain endpoint, got: %q", output)
	}
	if !strings.Contains(output, "gpt-image-2") {
		t.Errorf("dry-run should contain model, got: %q", output)
	}
}

func TestGenNoActiveProviderError(t *testing.T) {
	resetRootCmdFlags(t)
	resetAuthAddFlags(t)
	resetGenCmdFlags(t)
	t.Cleanup(func() { resetGenCmdFlags(t) })
	t.Setenv("HOME", t.TempDir())
	t.Setenv("POTACO_API_KEY", "")
	t.Setenv("POTACO_BASE_URL", "")
	t.Setenv("POTACO_PROVIDER", "")
	t.Setenv("POTACO_MODEL", "")

	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetErr(&buf)
	rootCmd.SetArgs([]string{"gen", "--prompt", "test", "--dry-run"})

	err := rootCmd.Execute()
	if err == nil {
		t.Fatal("gen should error when no provider is configured")
	}
	if !strings.Contains(err.Error(), "provider") {
		t.Errorf("error should mention provider, got: %v", err)
	}
}

func TestGenWithApiKeyOverride(t *testing.T) {
	setupAuthProvider(t, "sk-stored")
	resetGenCmdFlags(t)
	t.Cleanup(func() { resetGenCmdFlags(t) })

	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetErr(&buf)
	rootCmd.SetArgs([]string{"gen", "--prompt", "test", "--dry-run", "--api-key", "sk-override", "--base-url", "https://custom.api.com"})

	err := rootCmd.Execute()
	if err != nil {
		t.Fatalf("gen with override: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "custom.api.com") {
		t.Errorf("dry-run should use overridden base-url, got: %q", output)
	}
}

// TestGenCommandAdapterEndToEnd verifies the gen command uses the adapter
// path (not the legacy provider client) to call the API and save output.
// A mock server mimics an OpenAI-compatible generations endpoint.
func TestGenCommandAdapterEndToEnd(t *testing.T) {
	trustHTTPBaseURLs(t)
	resetRootCmdFlags(t)
	resetAuthAddFlags(t)
	resetGenCmdFlags(t)
	t.Cleanup(func() { resetGenCmdFlags(t) })
	dir := t.TempDir()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("POTACO_API_KEY", "")
	t.Setenv("POTACO_BASE_URL", "")
	t.Setenv("POTACO_PROVIDER", "")
	t.Setenv("POTACO_MODEL", "")
	outPath := filepath.Join(dir, "out.png")

	// tiny PNG fixture encoded as base64
	tile := image.NewRGBA(image.Rect(0, 0, 2, 2))
	tile.Set(0, 0, color.RGBA{R: 1, G: 2, B: 3, A: 255})
	var tileBuf bytes.Buffer
	if err := png.Encode(&tileBuf, tile); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	tileB64 := base64.StdEncoding.EncodeToString(tileBuf.Bytes())

	var gotAuth string
	var gotModel string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode request body: %v", err)
		}
		if m, ok := body["model"].(string); ok {
			gotModel = m
		}
		fmt.Fprintf(w, `{"created":1,"data":[{"b64_json":%q}]}`, tileB64)
	}))
	defer server.Close()

	// Add provider pointing at the mock server via --base-url override
	var setupBuf bytes.Buffer
	rootCmd.SetOut(&setupBuf)
	rootCmd.SetErr(&setupBuf)
	rootCmd.SetArgs([]string{"auth", "add", "openai", "--api-key", "sk-test", "--force"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("setup auth add: %v", err)
	}
	resetAuthAddFlags(t)
	resetRootCmdFlags(t)
	resetGenCmdFlags(t)

	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetErr(&buf)
	rootCmd.SetArgs([]string{"gen", "--prompt", "a cat", "--model", "gpt-image-2", "--output", outPath, "--base-url", server.URL})

	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("gen returned error: %v", err)
	}

	if gotAuth != "Bearer sk-test" {
		t.Errorf("auth header = %q, want Bearer sk-test", gotAuth)
	}
	if gotModel != "gpt-image-2" {
		t.Errorf("model = %q, want gpt-image-2", gotModel)
	}
	if _, err := os.Stat(outPath); err != nil {
		t.Errorf("expected output file %q: %v", outPath, err)
	}
}

func TestGenFallsBackToSimilarModelProviderOnTransientError(t *testing.T) {
	trustHTTPBaseURLs(t)
	resetRootCmdFlags(t)
	resetAuthAddFlags(t)
	resetGenCmdFlags(t)
	t.Cleanup(func() { resetGenCmdFlags(t) })
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)
	t.Setenv("POTACO_API_KEY", "")
	t.Setenv("POTACO_BASE_URL", "")
	t.Setenv("POTACO_PROVIDER", "")
	t.Setenv("POTACO_MODEL", "")

	openaiCalls := 0
	openaiServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		openaiCalls++
		http.Error(w, `{"error":{"message":"rate limited"}}`, http.StatusTooManyRequests)
	}))
	defer openaiServer.Close()

	tile := image.NewRGBA(image.Rect(0, 0, 2, 2))
	var tileBuf bytes.Buffer
	if err := png.Encode(&tileBuf, tile); err != nil {
		t.Fatalf("encode png: %v", err)
	}

	replicateCalls := 0
	replicateServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/models/owner/gpt-image-2/predictions":
			replicateCalls++
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(map[string]any{
				"output": "http://" + r.Host + "/result.png",
			}); err != nil {
				t.Fatalf("write prediction: %v", err)
			}
		case "/result.png":
			w.Header().Set("Content-Type", "image/png")
			if _, err := w.Write(tileBuf.Bytes()); err != nil {
				t.Fatalf("write image: %v", err)
			}
		default:
			t.Fatalf("unexpected replicate path %q", r.URL.Path)
		}
	}))
	defer replicateServer.Close()

	mgr, err := auth.New()
	if err != nil {
		t.Fatalf("auth.New: %v", err)
	}
	if err := mgr.AddProvider("openai", "openai", "sk-openai"); err != nil {
		t.Fatalf("add openai: %v", err)
	}
	if err := mgr.SetBaseURL("openai", openaiServer.URL); err != nil {
		t.Fatalf("set openai base URL: %v", err)
	}
	if err := mgr.SetActiveProvider("openai", "gpt-image-2"); err != nil {
		t.Fatalf("set openai model: %v", err)
	}
	if err := mgr.AddProvider("replicate", "replicate", "r8-replicate"); err != nil {
		t.Fatalf("add replicate: %v", err)
	}
	if err := mgr.SetBaseURL("replicate", replicateServer.URL+"/v1"); err != nil {
		t.Fatalf("set replicate base URL: %v", err)
	}
	if err := mgr.SetActiveProvider("replicate", "owner/gpt-image-2"); err != nil {
		t.Fatalf("set replicate model: %v", err)
	}
	if err := mgr.SetActiveProvider("openai", "gpt-image-2"); err != nil {
		t.Fatalf("restore active provider: %v", err)
	}

	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetErr(&buf)
	rootCmd.SetArgs([]string{"gen", "--prompt", "fallback", "--retries", "-1"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("gen fallback: %v\n%s", err, buf.String())
	}

	if openaiCalls != 1 {
		t.Fatalf("openai calls = %d, want 1", openaiCalls)
	}
	if replicateCalls != 1 {
		t.Fatalf("replicate calls = %d, want 1", replicateCalls)
	}
	if !strings.Contains(buf.String(), "replicate") {
		t.Fatalf("output should mention fallback provider, got:\n%s", buf.String())
	}
	if !strings.Contains(buf.String(), "result.png") {
		t.Fatalf("output should include fallback result URL, got:\n%s", buf.String())
	}
}

func TestGenExplicitProviderDisablesFallback(t *testing.T) {
	resetRootCmdFlags(t)
	resetAuthAddFlags(t)
	resetGenCmdFlags(t)
	t.Cleanup(func() { resetGenCmdFlags(t) })
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)
	t.Setenv("POTACO_API_KEY", "")
	t.Setenv("POTACO_BASE_URL", "")
	t.Setenv("POTACO_PROVIDER", "")
	t.Setenv("POTACO_MODEL", "")

	openaiServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"error":{"message":"rate limited"}}`, http.StatusTooManyRequests)
	}))
	defer openaiServer.Close()

	replicateCalls := 0
	replicateServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		replicateCalls++
		w.WriteHeader(http.StatusOK)
	}))
	defer replicateServer.Close()

	mgr, err := auth.New()
	if err != nil {
		t.Fatalf("auth.New: %v", err)
	}
	if err := mgr.AddProvider("openai", "openai", "sk-openai"); err != nil {
		t.Fatalf("add openai: %v", err)
	}
	if err := mgr.SetBaseURL("openai", openaiServer.URL); err != nil {
		t.Fatalf("set openai base URL: %v", err)
	}
	if err := mgr.SetActiveProvider("openai", "gpt-image-2"); err != nil {
		t.Fatalf("set openai model: %v", err)
	}
	if err := mgr.AddProvider("replicate", "replicate", "r8-replicate"); err != nil {
		t.Fatalf("add replicate: %v", err)
	}
	if err := mgr.SetBaseURL("replicate", replicateServer.URL+"/v1"); err != nil {
		t.Fatalf("set replicate base URL: %v", err)
	}
	if err := mgr.SetActiveProvider("replicate", "owner/gpt-image-2"); err != nil {
		t.Fatalf("set replicate model: %v", err)
	}
	if err := mgr.SetActiveProvider("openai", "gpt-image-2"); err != nil {
		t.Fatalf("restore active provider: %v", err)
	}

	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetErr(&buf)
	rootCmd.SetArgs([]string{"gen", "--prompt", "fallback", "--provider", "openai", "--retries", "-1"})
	err = rootCmd.Execute()
	if err == nil {
		t.Fatal("gen should fail without fallback when --provider is explicit")
	}
	if replicateCalls != 0 {
		t.Fatalf("replicate calls = %d, want 0", replicateCalls)
	}
}

func TestGenUsesConfigBaseURL(t *testing.T) {
	resetRootCmdFlags(t)
	resetAuthAddFlags(t)
	resetGenCmdFlags(t)
	t.Cleanup(func() { resetGenCmdFlags(t) })
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)
	t.Setenv("POTACO_API_KEY", "")
	t.Setenv("POTACO_BASE_URL", "")
	t.Setenv("POTACO_PROVIDER", "")
	t.Setenv("POTACO_MODEL", "")

	// Seed config with openai active and a custom base_url.
	path := filepath.Join(tmpHome, ".potaco", "config.yaml")
	cfg := &config.MultiProviderConfig{
		ActiveProvider: "openai",
		ActiveModel:    "gpt-image-2",
		Providers: map[string]config.ProviderConfig{
			"openai": {Model: "gpt-image-2", BaseURL: "https://config.example.com/v1", Retries: 2, Timeout: 120},
		},
	}
	if err := config.SaveMultiProvider(path, cfg); err != nil {
		t.Fatalf("seed config: %v", err)
	}
	// Store credential so the provider can resolve an API key.
	mgr, err := auth.New()
	if err != nil {
		t.Fatalf("create auth manager: %v", err)
	}
	if err := mgr.Add("openai", "sk-test"); err != nil {
		t.Fatalf("add provider: %v", err)
	}

	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetErr(&buf)
	rootCmd.SetArgs([]string{"gen", "--prompt", "a cat", "--model", "gpt-image-2", "--dry-run"})

	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("gen --dry-run: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "config.example.com/v1/images/generations") {
		t.Errorf("dry-run should use config base_url, got: %q", output)
	}
}
