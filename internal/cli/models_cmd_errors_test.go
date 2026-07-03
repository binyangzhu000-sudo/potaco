package cli

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func TestModelsListSpecificProviderNotConnected(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	resetRootCmdFlags(t)
	resetModelsCmdFlags(t)
	t.Cleanup(func() { resetModelsCmdFlags(t) })

	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetArgs([]string{"models", "list", "fal"})
	err := rootCmd.Execute()
	if err == nil {
		t.Fatal("expected error for unconnected provider")
	}
	if !strings.Contains(err.Error(), "not connected") {
		t.Errorf("error should mention not connected, got: %v", err)
	}
}

func TestModelsUnknownProvider(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	resetRootCmdFlags(t)
	resetModelsCmdFlags(t)
	t.Cleanup(func() { resetModelsCmdFlags(t) })

	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetArgs([]string{"models", "unknown-provider"})
	err := rootCmd.Execute()
	if err == nil {
		t.Fatal("expected error for unknown provider")
	}
	if !strings.Contains(err.Error(), "unknown provider") {
		t.Errorf("error should mention unknown provider, got: %v", err)
	}
}

func TestModelsListUnknownProvider(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	resetRootCmdFlags(t)
	resetModelsCmdFlags(t)
	t.Cleanup(func() { resetModelsCmdFlags(t) })

	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetArgs([]string{"models", "list", "unknown-provider"})
	err := rootCmd.Execute()
	if err == nil {
		t.Fatal("expected error for unknown provider")
	}
	if !strings.Contains(err.Error(), "unknown provider") {
		t.Errorf("error should mention unknown provider, got: %v", err)
	}
}

func TestModelsDiscoveryError(t *testing.T) {
	trustHTTPBaseURLs(t)
	setupAuthProviderForProvider(t, "openai", "sk-test", "gpt-image-2")
	resetModelsCmdFlags(t)
	t.Cleanup(func() { resetModelsCmdFlags(t) })

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetArgs([]string{"models", "list", "--base-url", srv.URL})
	err := rootCmd.Execute()
	if err == nil {
		t.Fatal("expected error when discovery fails")
	}
	if !strings.Contains(err.Error(), "discover models") {
		t.Errorf("error should mention discover models, got: %v", err)
	}
}

func TestModelsHelp(t *testing.T) {
	resetModelsCmdFlags(t)
	t.Cleanup(func() { resetModelsCmdFlags(t) })

	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetArgs([]string{"models", "--help"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("Execute: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "models [provider]") {
		t.Errorf("help should show usage 'models [provider]', got: %s", output)
	}
	if !strings.Contains(output, "list") {
		t.Errorf("help should list subcommand 'list', got: %s", output)
	}
	if strings.Contains(output, "--params") {
		t.Errorf("help should not list --params flag, got: %s", output)
	}
}

func TestModelsListHelp(t *testing.T) {
	resetModelsCmdFlags(t)
	t.Cleanup(func() { resetModelsCmdFlags(t) })

	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetArgs([]string{"models", "list", "--help"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("Execute: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "list [provider]") {
		t.Errorf("help should show usage 'list [provider]', got: %s", output)
	}
}

func TestModelsMaximumNArgs(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	resetRootCmdFlags(t)
	resetModelsCmdFlags(t)
	t.Cleanup(func() { resetModelsCmdFlags(t) })

	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetArgs([]string{"models", "openai", "extra"})
	err := rootCmd.Execute()
	if err == nil {
		t.Fatal("expected error for too many args")
	}
	if !strings.Contains(err.Error(), "accepts at most 1 arg") {
		t.Errorf("error should mention arg limit, got: %v", err)
	}
}

func TestModelsListMaximumNArgs(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	resetRootCmdFlags(t)
	resetModelsCmdFlags(t)
	t.Cleanup(func() { resetModelsCmdFlags(t) })

	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetArgs([]string{"models", "list", "openai", "extra"})
	err := rootCmd.Execute()
	if err == nil {
		t.Fatal("expected error for too many args")
	}
	if !strings.Contains(err.Error(), "accepts at most 1 arg") {
		t.Errorf("error should mention arg limit, got: %v", err)
	}
}

func resetModelsCmdFlags(t *testing.T) {
	t.Helper()
	for _, name := range []string{"base-url", "api-key"} {
		flag := modelsCmd.PersistentFlags().Lookup(name)
		if flag == nil {
			continue
		}
		if err := flag.Value.Set(flag.DefValue); err != nil {
			t.Fatalf("reset %s flag: %v", name, err)
		}
		flag.Changed = false
	}
	for _, name := range []string{"base-url", "api-key"} {
		flag := modelsListCmd.Flags().Lookup(name)
		if flag == nil {
			continue
		}
		if err := flag.Value.Set(flag.DefValue); err != nil {
			t.Fatalf("reset %s child flag: %v", name, err)
		}
		flag.Changed = false
	}
	for _, cmd := range []*cobra.Command{modelsCmd, modelsListCmd} {
		for _, name := range []string{"help", "version"} {
			flag := cmd.Flags().Lookup(name)
			if flag == nil {
				continue
			}
			if err := flag.Value.Set("false"); err != nil {
				t.Fatalf("reset %s flag on %s: %v", name, cmd.Name(), err)
			}
			flag.Changed = false
		}
	}
}
