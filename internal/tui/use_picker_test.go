package tui

import (
	"testing"

	"github.com/ncxton/potaco/internal/auth"
)

func TestRunUsePickerNoProvidersReturnsError(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	err := RunUsePicker()
	if err == nil {
		t.Fatal("expected error when no providers connected")
	}
}

func TestRunUsePickerCancelModelPromptDoesNotSwitchProvider(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	mgr, err := auth.New()
	if err != nil {
		t.Fatalf("init auth: %v", err)
	}
	if err := mgr.AddProvider("openai", "openai", "sk-openai"); err != nil {
		t.Fatalf("add openai: %v", err)
	}
	if err := mgr.AddProvider("fal", "fal", "fal-test"); err != nil {
		t.Fatalf("add fal: %v", err)
	}
	if err := mgr.SetActiveProvider("openai", "gpt-image-1"); err != nil {
		t.Fatalf("set active: %v", err)
	}

	origSelect := runSelectPrompt
	origConfirm := runConfirmPrompt
	runSelectPrompt = func(string, []promptOption) (string, error) {
		return "fal", nil
	}
	runConfirmPrompt = func(string) (bool, error) {
		return false, errCancelled
	}
	t.Cleanup(func() {
		runSelectPrompt = origSelect
		runConfirmPrompt = origConfirm
	})

	if err := RunUsePicker(); err != nil {
		t.Fatalf("RunUsePicker: %v", err)
	}
	provider, model, err := mgr.GetActiveProvider()
	if err != nil {
		t.Fatalf("get active provider: %v", err)
	}
	if provider != "openai" || model != "gpt-image-1" {
		t.Fatalf("active provider changed after cancel: provider=%q model=%q", provider, model)
	}
}
