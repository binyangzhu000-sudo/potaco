package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func trustHTTPBaseURLs(t *testing.T) {
	t.Helper()
	oldConfirmPrompt := runConfirmPrompt
	t.Cleanup(func() { runConfirmPrompt = oldConfirmPrompt })
	runConfirmPrompt = func(string) (bool, error) { return true, nil }
}

func TestPromptBaseURLRejectsInvalidURL(t *testing.T) {
	oldInputPrompt := runInputPrompt
	t.Cleanup(func() { runInputPrompt = oldInputPrompt })

	runInputPrompt = func(label, placeholder string, secret bool) (string, error) {
		return "not-a-url", nil
	}

	if got, err := promptBaseURL("custom", "openai"); err == nil {
		t.Fatalf("promptBaseURL = %q, want invalid URL error", got)
	}
}

func TestPromptBaseURLConfirmsInsecureHTTP(t *testing.T) {
	oldInputPrompt := runInputPrompt
	oldConfirmPrompt := runConfirmPrompt
	t.Cleanup(func() {
		runInputPrompt = oldInputPrompt
		runConfirmPrompt = oldConfirmPrompt
	})

	runInputPrompt = func(label, placeholder string, secret bool) (string, error) {
		return "http://localhost:8080/v1/", nil
	}
	var confirmLabel string
	runConfirmPrompt = func(label string) (bool, error) {
		confirmLabel = label
		return true, nil
	}

	got, err := promptBaseURL("custom", "openai")
	if err != nil {
		t.Fatalf("promptBaseURL: %v", err)
	}
	if got != "http://localhost:8080/v1" {
		t.Fatalf("base URL = %q, want normalized HTTP URL", got)
	}
	if !strings.Contains(confirmLabel, "") || !strings.Contains(confirmLabel, "Danger") || !strings.Contains(confirmLabel, "http://localhost:8080/v1") {
		t.Fatalf("confirm prompt = %q, want warning icon, danger text, and URL", confirmLabel)
	}
}

func TestPromptBaseURLCancelsInsecureHTTPWhenNotTrusted(t *testing.T) {
	oldInputPrompt := runInputPrompt
	oldConfirmPrompt := runConfirmPrompt
	t.Cleanup(func() {
		runInputPrompt = oldInputPrompt
		runConfirmPrompt = oldConfirmPrompt
	})

	runInputPrompt = func(label, placeholder string, secret bool) (string, error) {
		return "http://localhost:8080/v1", nil
	}
	runConfirmPrompt = func(label string) (bool, error) {
		return false, nil
	}

	if got, err := promptBaseURL("custom", "openai"); !isCancelled(err) {
		t.Fatalf("promptBaseURL = %q, %v; want cancelled", got, err)
	}
}

func TestRunAuthAddCancelsManualModelWithoutWritingConfigOrCredentials(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	oldInputPrompt := runInputPrompt
	oldConfirmPrompt := runConfirmPrompt
	defer func() {
		runInputPrompt = oldInputPrompt
		runConfirmPrompt = oldConfirmPrompt
	}()

	runInputPrompt = func(label, placeholder string, secret bool) (string, error) {
		switch {
		case strings.Contains(label, "API key"):
			return "r8_test", nil
		case strings.Contains(label, "model"):
			return "", nil
		default:
			return "", nil
		}
	}
	runConfirmPrompt = func(label string) (bool, error) {
		t.Fatalf("RunAuthAdd should not confirm failed verification; prompt = %q", label)
		return false, nil
	}

	err := RunAuthAdd("replicate")
	if err == nil {
		t.Fatal("RunAuthAdd should error when manual model ID is empty")
	}
	if _, statErr := os.Stat(filepath.Join(home, ".potaco", "config.yaml")); !os.IsNotExist(statErr) {
		t.Fatalf("config should not be written, stat err = %v", statErr)
	}
	if _, statErr := os.Stat(filepath.Join(home, ".potaco", "credentials.enc")); !os.IsNotExist(statErr) {
		t.Fatalf("credentials should not be written, stat err = %v", statErr)
	}
}
