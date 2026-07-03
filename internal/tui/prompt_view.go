package tui

import (
	"strings"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func (m *promptState) View() tea.View {
	var b strings.Builder
	b.WriteString("\n")
	if m.kind == promptKindConfirm {
		b.WriteString(m.confirmLines())
		b.WriteString("\n\n")
		b.WriteString(m.help())
		b.WriteString("\n")
		view := tea.NewView(b.String())
		view.AltScreen = true
		view.Cursor = tea.NewCursor(confirmCursorX(m.title, m.value), confirmCursorY(m.title))
		return view
	}

	b.WriteString(renderPromptTitle(m.title))
	b.WriteString("\n\n")
	switch m.kind {
	case promptKindSelect:
		m.viewSelect(&b)
	case promptKindInput:
		m.viewInput(&b)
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
			label = promptPickerStyle.Render(label)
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

func (m *promptState) confirmLines() string {
	lines := strings.Split(m.title, "\n")
	last := len(lines) - 1
	for i, line := range lines {
		lines[i] = promptTextInset + promptTitleStyle.Render(line)
		if i == last {
			lines[i] += " " + promptFocusStyle.Render("[Y/n] ") + m.value
		}
	}
	return strings.Join(lines, "\n")
}

func (m *promptState) help() string {
	switch m.kind {
	case promptKindSelect:
		return renderHelp("", "up/down", " navigate  ", "enter", " select  ", "esc", " cancel")
	case promptKindInput:
		return renderHelp("", "enter", " submit  ", "esc", " cancel")
	case promptKindConfirm:
		return renderHelp("", "y/n", " answer  ", "enter", " submit  ", "esc", " cancel")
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

func confirmCursorX(title, value string) int {
	lines := strings.Split(title, "\n")
	lastLine := lines[len(lines)-1]
	return lipgloss.Width(promptTextInset) + lipgloss.Width(lastLine) + 1 + lipgloss.Width("[Y/n] ") + lipgloss.Width(value)
}

func confirmCursorY(title string) int {
	return len(strings.Split(title, "\n"))
}

func renderPromptTitle(title string) string {
	lines := strings.Split(title, "\n")
	for i, line := range lines {
		lines[i] = promptTextInset + promptTitleStyle.Render(line)
	}
	return strings.Join(lines, "\n")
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
