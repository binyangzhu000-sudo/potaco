package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestIsInteractiveReturnsFalseInTestEnv(t *testing.T) {
	if IsInteractive() {
		t.Error("IsInteractive() should return false when stdin is not a TTY")
	}
}

func TestIsInteractiveReturnsFalseWhenNonInteractiveEnv(t *testing.T) {
	t.Setenv("POTACO_NON_INTERACTIVE", "1")
	if IsInteractive() {
		t.Error("IsInteractive() should return false when POTACO_NON_INTERACTIVE=1")
	}
}

func TestIsInteractiveReturnsFalseWhenSetNonInteractiveTrue(t *testing.T) {
	orig := nonInteractive
	t.Cleanup(func() { nonInteractive = orig })
	SetNonInteractive(true)
	if IsInteractive() {
		t.Error("IsInteractive() should return false after SetNonInteractive(true)")
	}
}

func TestIsTTYReturnsFalseInTestEnv(t *testing.T) {
	if IsTTY() {
		t.Error("IsTTY() should return false when stdin is not a character device")
	}
}

func TestIsCancelledRecognizesPromptCancel(t *testing.T) {
	if !isCancelled(errCancelled) {
		t.Fatal("isCancelled should recognize prompt cancellation")
	}
}

func TestPromptInputMasksSecretAndPreservesValue(t *testing.T) {
	m := &promptState{kind: promptKindInput, title: "Enter key", secret: true}

	m.Update(tea.KeyPressMsg(tea.Key{Text: "sk-test"}))

	if m.value != "sk-test" {
		t.Fatalf("value = %q, want sk-test", m.value)
	}
	view := m.View().Content
	if strings.Contains(view, "sk-test") {
		t.Fatalf("secret view leaked value:\n%s", view)
	}
	if !strings.Contains(view, "*******") {
		t.Fatalf("secret view missing mask:\n%s", view)
	}
}

func TestPromptInputHandlesPasteAndShowsCursor(t *testing.T) {
	m := &promptState{kind: promptKindInput, title: "Enter URL"}

	m.Update(tea.PasteMsg{Content: "https://api.example.com/v1"})

	if m.value != "https://api.example.com/v1" {
		t.Fatalf("value = %q, want pasted URL", m.value)
	}
	view := m.View()
	if view.Cursor == nil {
		t.Fatal("input view should expose a cursor")
	}
}

func TestPromptHelpBoldsKeystrokes(t *testing.T) {
	m := &promptState{kind: promptKindInput, title: "Enter"}

	view := m.View().Content
	if strings.Contains(view, "🥔") {
		t.Fatalf("prompt title should not include emoji:\n%q", view)
	}
	if !strings.Contains(view, "\x1b[1;90menter") {
		t.Fatalf("help should bold enter key:\n%q", view)
	}
	if !strings.Contains(view, "\x1b[1;90mesc") {
		t.Fatalf("help should bold esc key:\n%q", view)
	}
}

func TestPromptSelectMovesAndSelectsValue(t *testing.T) {
	m := &promptState{
		kind:  promptKindSelect,
		title: "Select provider",
		options: []promptOption{
			{Label: "OpenAI", Value: "openai"},
			{Label: "fal", Value: "fal"},
		},
	}

	m.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyDown}))
	_, cmd := m.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyEnter}))

	if cmd == nil {
		t.Fatal("enter should quit the prompt")
	}
	if m.selected != "fal" {
		t.Fatalf("selected = %q, want fal", m.selected)
	}
}

func TestPromptConfirmSpaceTogglesWithBubbleTeaV2Keystroke(t *testing.T) {
	m := &promptState{kind: promptKindConfirm, title: "Confirm?"}

	m.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeySpace}))

	if !m.confirm {
		t.Fatal("space should toggle confirm to true")
	}
}

func TestPromptConfirmChooseYesNoAndCtrlCCancels(t *testing.T) {
	m := &promptState{kind: promptKindConfirm, title: "Confirm?"}

	_, cmd := m.Update(tea.KeyPressMsg(tea.Key{Text: "y", Code: 'y'}))

	if cmd == nil {
		t.Fatal("y should quit prompt")
	}
	if !m.confirm {
		t.Fatal("y should confirm")
	}

	m = &promptState{kind: promptKindConfirm, title: "Confirm?", confirm: true}
	_, cmd = m.Update(tea.KeyPressMsg(tea.Key{Text: "n", Code: 'n'}))
	if cmd == nil {
		t.Fatal("n should quit prompt")
	}
	if m.confirm {
		t.Fatal("n should reject")
	}

	m = &promptState{kind: promptKindInput, title: "Enter"}
	_, cmd = m.Update(tea.KeyPressMsg(tea.Key{Code: 'c', Mod: tea.ModCtrl}))
	if cmd == nil {
		t.Fatal("ctrl+c should quit prompt")
	}
	if !m.cancel {
		t.Fatal("ctrl+c should cancel")
	}
}
