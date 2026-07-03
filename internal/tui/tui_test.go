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

func TestPrintSuccessRendersGreenMessage(t *testing.T) {
	oldStdout := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	os.Stdout = w
	t.Cleanup(func() { os.Stdout = oldStdout })

	printSuccess("Provider '%s' added successfully.", "openai")

	if err := w.Close(); err != nil {
		t.Fatalf("close writer: %v", err)
	}
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("read output: %v", err)
	}
	if !strings.Contains(string(out), "\x1b[38;5;42m Provider 'openai' added successfully.") {
		t.Fatalf("success output should be green, got %q", string(out))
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

func TestPromptHelpRendersPlainKeysAndMutedActions(t *testing.T) {
	m := &promptState{kind: promptKindInput, title: "Enter"}

	view := m.View().Content
	if strings.Contains(view, "🥔") {
		t.Fatalf("prompt title should not include emoji:\n%q", view)
	}
	if !strings.Contains(view, "  \x1b[1mEnter") {
		t.Fatalf("title should align with prompt text column:\n%q", view)
	}
	if !strings.Contains(view, "  \x1b[1mEnter\x1b[m\n\n") {
		t.Fatalf("title should have one blank line before content:\n%q", view)
	}
	if !strings.Contains(view, "\n  enter") {
		t.Fatalf("help should align with prompt text column:\n%q", view)
	}
	if strings.Contains(view, "\x1b[1menter") || strings.Contains(view, "\x1b[37menter") {
		t.Fatalf("help key should not be bold:\n%q", view)
	}
	if strings.Contains(view, "\x1b[38;5;240menter") || strings.Contains(view, "\x1b[38;5;240mesc") {
		t.Fatalf("help key should not be muted:\n%q", view)
	}
	if !strings.Contains(view, "\x1b[38;5;240m submit") {
		t.Fatalf("help description should stay muted:\n%q", view)
	}
	if !strings.Contains(view, "\x1b[mesc\x1b[38;5;240m cancel") {
		t.Fatalf("help cancel action should be muted while esc stays plain:\n%q", view)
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
	if view := m.View().Content; strings.Contains(view, "\x1b[7m") || !strings.Contains(view, "\x1b[38;5;42mOpenAI") {
		t.Fatalf("focused select option should use color-only highlight:\n%q", view)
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

func TestPromptConfirmRendersTypedYesNoInput(t *testing.T) {
	m := &promptState{kind: promptKindConfirm, title: "Confirm?"}

	m.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeySpace}))

	if m.value != "" {
		t.Fatalf("space should not change confirm input, got %q", m.value)
	}
	view := m.View()
	if view.Cursor == nil {
		t.Fatal("confirm view should expose a cursor")
	}
	if view.Cursor.Y != 1 {
		t.Fatalf("confirm cursor Y = %d, want inline title row 1", view.Cursor.Y)
	}
	if strings.Contains(view.Content, "> Yes") || strings.Contains(view.Content, "> No") {
		t.Fatalf("confirm view should not show picker marker:\n%q", view.Content)
	}
	if !strings.Contains(view.Content, "Confirm?\x1b[m [Y/n] ") {
		t.Fatalf("confirm view should show inline typed default:\n%q", view.Content)
	}
	if strings.Contains(view.Content, "Confirm?\x1b[m\n\n") {
		t.Fatalf("confirm input should stay on title line:\n%q", view.Content)
	}
}

func TestPromptConfirmKeepsInputOnLastQuestionLine(t *testing.T) {
	m := &promptState{kind: promptKindConfirm, title: "Verification failed: unsupported protocol\nAdd anyway?"}

	view := m.View()

	if view.Cursor == nil {
		t.Fatal("confirm view should expose a cursor")
	}
	if view.Cursor.Y != 2 {
		t.Fatalf("confirm cursor Y = %d, want last title row 2", view.Cursor.Y)
	}
	if !strings.Contains(view.Content, "\n  \x1b[1mAdd anyway?\x1b[m [Y/n] ") {
		t.Fatalf("confirm input should stay on last question line:\n%q", view.Content)
	}
	if strings.Contains(view.Content, "unsupported protocol\x1b[m [Y/n]") {
		t.Fatalf("confirm input should not attach to the error line:\n%q", view.Content)
	}
}

func TestPromptConfirmChooseYesNoAndCtrlCCancels(t *testing.T) {
	m := &promptState{kind: promptKindConfirm, title: "Confirm?"}

	_, cmd := m.Update(tea.KeyPressMsg(tea.Key{Text: "y", Code: 'y'}))
	if cmd != nil {
		t.Fatal("typing y should not quit until enter")
	}
	_, cmd = m.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyEnter}))

	if cmd == nil {
		t.Fatal("enter should quit prompt")
	}
	if !m.confirm {
		t.Fatal("y should confirm")
	}

	m = &promptState{kind: promptKindConfirm, title: "Confirm?", confirm: true}
	_, cmd = m.Update(tea.KeyPressMsg(tea.Key{Text: "n", Code: 'n'}))
	if cmd != nil {
		t.Fatal("typing n should not quit until enter")
	}
	_, cmd = m.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyEnter}))
	if cmd == nil {
		t.Fatal("enter should quit prompt")
	}
	if m.confirm {
		t.Fatal("n should reject")
	}

	m = &promptState{kind: promptKindConfirm, title: "Confirm?"}
	_, cmd = m.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyEnter}))
	if cmd == nil {
		t.Fatal("enter should quit prompt")
	}
	if !m.confirm {
		t.Fatal("empty answer should default to yes")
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
