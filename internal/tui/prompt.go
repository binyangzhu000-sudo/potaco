package tui

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

var (
	errCancelled = errors.New("cancelled")

	runSelectPrompt  = runSelect
	runInputPrompt   = runInput
	runConfirmPrompt = ConfirmAction

	promptTitleStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("42"))
	promptFocusStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("6"))
	promptMutedStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	promptKeyStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("7"))
	promptErrorStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("203"))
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
	p := tea.NewProgram(m, tea.WithOutput(os.Stderr))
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

func (m *promptState) Init() tea.Cmd {
	return nil
}

func (m *promptState) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.PasteMsg:
		if m.kind == promptKindInput {
			m.value += msg.Content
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
		m.done = true
		return m, tea.Quit
	case "left", "right", "tab", "up", "down", "space":
		m.confirm = !m.confirm
	default:
		switch strings.ToLower(key.Key().Text) {
		case "y":
			m.confirm = true
			m.done = true
			return m, tea.Quit
		case "n":
			m.confirm = false
			m.done = true
			return m, tea.Quit
		}
	}
	return m, nil
}

func trimLastRune(s string) string {
	if s == "" {
		return ""
	}
	_, size := utf8.DecodeLastRuneInString(s)
	return s[:len(s)-size]
}

func (m *promptState) View() tea.View {
	var b strings.Builder
	b.WriteString("\n")
	b.WriteString(renderPromptTitle(m.title))
	b.WriteString("\n\n")
	switch m.kind {
	case promptKindSelect:
		m.viewSelect(&b)
	case promptKindInput:
		m.viewInput(&b)
	case promptKindConfirm:
		m.viewConfirm(&b)
	}
	b.WriteString("\n")
	b.WriteString(m.help())
	b.WriteString("\n")
	view := tea.NewView(b.String())
	view.AltScreen = true
	if m.kind == promptKindInput {
		view.Cursor = tea.NewCursor(inputCursorX(m.inputDisplayValue()), inputLineY)
	}
	return view
}

func (m *promptState) viewSelect(b *strings.Builder) {
	if len(m.options) == 0 {
		b.WriteString(promptErrorStyle.Render("  No options available."))
		b.WriteString("\n")
		return
	}
	for i, option := range m.options {
		cursor := "  "
		label := option.Label
		if i == m.cursor {
			cursor = " "
			label = promptFocusStyle.Render(label)
		}
		b.WriteString(cursor)
		b.WriteString(label)
		b.WriteString("\n")
	}
}

func (m *promptState) viewInput(b *strings.Builder) {
	b.WriteString(promptFocusStyle.Render("> "))
	b.WriteString(m.inputDisplayValue())
	b.WriteString("\n")
}

func (m *promptState) viewConfirm(b *strings.Builder) {
	yes := "Yes"
	no := "No"
	if m.confirm {
		yes = promptFocusStyle.Render("Yes")
	} else {
		no = promptFocusStyle.Render("No")
	}
	b.WriteString(promptTextInset)
	b.WriteString(yes)
	b.WriteString("    ")
	b.WriteString(no)
	b.WriteString("\n")
}

func (m *promptState) help() string {
	switch m.kind {
	case promptKindSelect:
		return renderHelp("", "up/down", " navigate  ", "enter", " select  ", "esc", " cancel")
	case promptKindInput:
		return renderHelp("", "enter", " submit  ", "esc", " cancel")
	case promptKindConfirm:
		return renderHelp("", "left/right", " toggle  ", "y/n", " choose  ", "enter", " submit  ", "esc", " cancel")
	default:
		return renderHelp("", "esc", " cancel")
	}
}

func (m *promptState) inputDisplayValue() string {
	if m.secret && m.value != "" {
		return strings.Repeat("*", utf8.RuneCountInString(m.value))
	}
	return m.value
}

func inputCursorX(value string) int {
	return 2 + lipgloss.Width(value)
}

func renderPromptTitle(title string) string {
	return promptTextInset + promptTitleStyle.Render(title)
}

func renderHelp(parts ...string) string {
	var b strings.Builder
	b.WriteString(promptTextInset)
	for i, part := range parts {
		if part == "" {
			continue
		}
		if i%2 == 1 {
			b.WriteString(promptKeyStyle.Render(part))
			continue
		}
		b.WriteString(promptMutedStyle.Render(part))
	}
	return b.String()
}
