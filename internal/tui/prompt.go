package tui

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"unicode/utf8"

	"charm.land/lipgloss/v2"
	tea "github.com/charmbracelet/bubbletea"
)

var (
	errCancelled = errors.New("cancelled")

	runSelectPrompt  = runSelect
	runInputPrompt   = runInput
	runConfirmPrompt = ConfirmAction

	promptTitleStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("42"))
	promptFocusStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("6"))
	promptMutedStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	promptErrorStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("203"))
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
	key, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}
	if key.Type == tea.KeyEsc || key.Type == tea.KeyCtrlC {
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

func (m *promptState) updateSelect(key tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch key.Type {
	case tea.KeyEnter:
		m.selected = m.options[m.cursor].Value
		return m, tea.Quit
	case tea.KeyDown, tea.KeyCtrlN, tea.KeyCtrlJ:
		m.cursor = (m.cursor + 1) % len(m.options)
	case tea.KeyUp, tea.KeyCtrlP, tea.KeyCtrlK:
		m.cursor = (m.cursor - 1 + len(m.options)) % len(m.options)
	}
	return m, nil
}

func (m *promptState) updateInput(key tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch key.Type {
	case tea.KeyEnter:
		m.done = true
		return m, tea.Quit
	case tea.KeyBackspace:
		m.value = trimLastRune(m.value)
	case tea.KeyRunes, tea.KeySpace:
		m.value += key.String()
	}
	return m, nil
}

func (m *promptState) updateConfirm(key tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch key.Type {
	case tea.KeyEnter:
		m.done = true
		return m, tea.Quit
	case tea.KeyLeft, tea.KeyRight, tea.KeyTab, tea.KeyUp, tea.KeyDown, tea.KeySpace:
		m.confirm = !m.confirm
	case tea.KeyRunes:
		switch strings.ToLower(key.String()) {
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

func (m *promptState) View() string {
	var b strings.Builder
	b.WriteString(promptTitleStyle.Render(m.title))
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
	b.WriteString(promptMutedStyle.Render(m.help()))
	b.WriteString("\n")
	return b.String()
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
			cursor = "> "
			label = promptFocusStyle.Render(label)
		}
		b.WriteString(cursor)
		b.WriteString(label)
		b.WriteString("\n")
	}
}

func (m *promptState) viewInput(b *strings.Builder) {
	value := m.value
	if m.secret && value != "" {
		value = strings.Repeat("*", utf8.RuneCountInString(value))
	}
	b.WriteString(promptFocusStyle.Render("> "))
	b.WriteString(value)
	b.WriteString("\n")
}

func (m *promptState) viewConfirm(b *strings.Builder) {
	yes := "Yes"
	no := "No"
	if m.confirm {
		yes = promptFocusStyle.Render("> Yes")
		no = "  No"
	} else {
		yes = "  Yes"
		no = promptFocusStyle.Render("> No")
	}
	b.WriteString(yes)
	b.WriteString("    ")
	b.WriteString(no)
	b.WriteString("\n")
}

func (m *promptState) help() string {
	switch m.kind {
	case promptKindSelect:
		return "up/down navigate  enter select  esc cancel"
	case promptKindInput:
		return "enter submit  esc cancel"
	case promptKindConfirm:
		return "left/right toggle  y/n choose  enter submit  esc cancel"
	default:
		return "esc cancel"
	}
}
