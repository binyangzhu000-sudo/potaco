package tui

import (
	"io"
	"os"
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

func TestPrintCancelledRendersRedIcon(t *testing.T) {
	oldStdout := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	os.Stdout = w
	t.Cleanup(func() { os.Stdout = oldStdout })

	printCancelled()

	if err := w.Close(); err != nil {
		t.Fatalf("close writer: %v", err)
	}
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("read output: %v", err)
	}
	if !strings.Contains(string(out), "\x1b[38;5;203m Cancelled.") {
		t.Fatalf("cancel output should be red with Nerd Font icon prefix, got %q", string(out))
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
	if !view.AltScreen {
		t.Fatal("input view should use alternate screen")
	}
}

func TestPromptHelpBoldsKeystrokes(t *testing.T) {
	m := &promptState{kind: promptKindInput, title: "Enter"}

	view := m.View().Content
	if strings.Contains(view, "🥔") {
		t.Fatalf("prompt title should not include emoji:\n%q", view)
	}
	if !strings.Contains(view, "  \x1b[1;38;5;42mEnter") {
		t.Fatalf("title should align with prompt text column:\n%q", view)
	}
	if !strings.Contains(view, "  \x1b[1;38;5;42mEnter\x1b[m\n\n") {
		t.Fatalf("title should have one blank line before content:\n%q", view)
	}
	if !strings.Contains(view, "\n  \x1b[37menter") {
		t.Fatalf("help should align with prompt text column:\n%q", view)
	}
	if strings.Contains(view, "\x1b[1;37menter") || strings.Contains(view, "\x1b[1menter") {
		t.Fatalf("help key should not be bold:\n%q", view)
	}
	if !strings.Contains(view, "\x1b[37menter") {
		t.Fatalf("help key should be white:\n%q", view)
	}
	if !strings.Contains(view, "\x1b[90m submit") {
		t.Fatalf("help description should stay muted:\n%q", view)
	}
	if !strings.Contains(view, "\x1b[37mesc") {
		t.Fatalf("help key should be white:\n%q", view)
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

	if view := m.View().Content; !strings.Contains(view, " ") || strings.Contains(view, "> OpenAI") {
		t.Fatalf("select view should use Nerd Font picker cursor:\n%q", view)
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
	if view := m.View().Content; strings.Contains(view, "> Yes") || strings.Contains(view, "> No") {
		t.Fatalf("confirm view should not show picker marker:\n%q", view)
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
