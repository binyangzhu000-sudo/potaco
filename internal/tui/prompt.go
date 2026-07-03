package tui

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
)

var (
	errCancelled = errors.New("cancelled")

	runSelectPrompt  = runSelect
	runInputPrompt   = runInput
	runConfirmPrompt = ConfirmAction

	promptTitleStyle   = lipgloss.NewStyle().Bold(true)
	promptFocusStyle   = lipgloss.NewStyle()
	promptPickerStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
	promptMutedStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	promptKeyStyle     = lipgloss.NewStyle()
	promptSuccessStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
	promptWarningStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("3"))
	promptErrorStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("203"))
)

const (
	promptTextInset = "  "
	inputLineY      = 3
)

type promptOption struct {
	Label string
	Value string
}

type promptKind int

const (
	promptKindSelect promptKind = iota
	promptKindInput
	promptKindConfirm
)

type promptState struct {
	kind     promptKind
	title    string
	options  []promptOption
	cursor   int
	value    string
	secret   bool
	confirm  bool
	done     bool
	cancel   bool
	selected string
}

func runSelect(title string, options []promptOption) (string, error) {
	if len(options) == 0 {
		return "", nil
	}
	m := &promptState{kind: promptKindSelect, title: title, options: options}
	result, err := runPrompt(m)
	if err != nil {
		return "", err
	}
	if result.cancel {
		return "", errCancelled
	}
	return result.selected, nil
}

func runInput(title, value string, secret bool) (string, error) {
	m := &promptState{kind: promptKindInput, title: title, value: value, secret: secret}
	result, err := runPrompt(m)
	if err != nil {
		return "", err
	}
	if result.cancel {
		return "", errCancelled
	}
	return result.value, nil
}

func ConfirmAction(prompt string) (bool, error) {
	m := &promptState{kind: promptKindConfirm, title: prompt}
	result, err := runPrompt(m)
	if err != nil {
		return false, err
	}
	if result.cancel {
		return false, errCancelled
	}
	return result.confirm, nil
}

func runPrompt(m *promptState) (*promptState, error) {
	p := newPromptProgram(m)
	result, err := p.Run()
	if err != nil {
		return nil, err
	}
	pm, ok := result.(*promptState)
	if !ok {
		return nil, fmt.Errorf("unexpected prompt model")
	}
	return pm, nil
}

func newPromptProgram(m tea.Model) *tea.Program {
	return tea.NewProgram(m, tea.WithOutput(os.Stderr), tea.WithColorProfile(colorprofile.ANSI256))
}

func (m *promptState) Init() tea.Cmd {
	return nil
}

func (m *promptState) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.PasteMsg:
		if m.kind == promptKindInput {
			m.value += msg.Content
		}
		if m.kind == promptKindConfirm {
			m.updateConfirmValue(msg.Content)
		}
		return m, nil
	default:
		key, ok := msg.(tea.KeyPressMsg)
		if !ok {
			return m, nil
		}
		k := key.Key()
		if k.Code == tea.KeyEsc || k.Code == 'c' && k.Mod == tea.ModCtrl {
			m.cancel = true
			return m, tea.Quit
		}
		switch m.kind {
		case promptKindSelect:
			return m.updateSelect(key)
		case promptKindInput:
			return m.updateInput(key)
		case promptKindConfirm:
			return m.updateConfirm(key)
		default:
			return m, nil
		}
	}
}

func (m *promptState) updateSelect(key tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch key.Keystroke() {
	case "enter":
		m.selected = m.options[m.cursor].Value
		return m, tea.Quit
	case "down", "ctrl+n", "ctrl+j":
		m.cursor = (m.cursor + 1) % len(m.options)
	case "up", "ctrl+p", "ctrl+k":
		m.cursor = (m.cursor - 1 + len(m.options)) % len(m.options)
	}
	return m, nil
}

func (m *promptState) updateInput(key tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch key.Keystroke() {
	case "enter":
		m.done = true
		return m, tea.Quit
	case "backspace":
		m.value = trimLastRune(m.value)
	default:
		m.value += key.Key().Text
	}
	return m, nil
}

func (m *promptState) updateConfirm(key tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch key.Keystroke() {
	case "enter":
		m.confirm = m.value != "n"
		m.done = true
		return m, tea.Quit
	case "backspace":
		m.value = trimLastRune(m.value)
	default:
		m.updateConfirmValue(key.Key().Text)
	}
	return m, nil
}

func (m *promptState) updateConfirmValue(text string) {
	for _, r := range strings.ToLower(text) {
		switch r {
		case 'y', 'n':
			m.value = string(r)
			return
		}
	}
}

func trimLastRune(s string) string {
	if s == "" {
		return ""
	}
	_, size := utf8.DecodeLastRuneInString(s)
	return s[:len(s)-size]
}
