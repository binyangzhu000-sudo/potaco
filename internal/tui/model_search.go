package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/ncxton/potaco/internal/adapter"
)

const customModelSentinel = "__potaco_custom_model__"

// searchModel is a custom Bubble Tea model for searching and selecting
// from a list of models by typing. The filter updates in real-time as
// the user types characters.
type searchModel struct {
	providerName string
	models       []adapter.Model
	filtered     []adapter.Model
	cursor       int
	query        string
	selected     string
	quitted      bool
}

// newSearchModel creates a new searchModel initialized with the given
// models. All models are shown initially (no filter applied).
func newSearchModel(providerName string, models []adapter.Model) *searchModel {
	return &searchModel{
		providerName: providerName,
		models:       models,
		filtered:     models,
	}
}

// Init implements tea.Model.
func (m *searchModel) Init() tea.Cmd {
	return nil
}

// applyFilter updates m.filtered based on the current query value.
// Filtering is case-insensitive and matches against both ID and DisplayName.
func (m *searchModel) applyFilter() {
	q := strings.ToLower(m.query)
	if q == "" {
		m.filtered = m.models
		m.clampCursor()
		return
	}
	m.filtered = nil
	for _, model := range m.models {
		if strings.Contains(strings.ToLower(model.ID), q) ||
			strings.Contains(strings.ToLower(model.DisplayName), q) {
			m.filtered = append(m.filtered, model)
		}
	}
	m.clampCursor()
}

// clampCursor ensures the cursor is within bounds of the filtered list.
func (m *searchModel) clampCursor() {
	if m.cursor < 0 {
		m.cursor = 0
	}
	if m.cursor > m.optionCount()-1 {
		m.cursor = max(0, m.optionCount()-1)
	}
}

func (m *searchModel) optionCount() int {
	return len(m.filtered) + 1
}

// Update implements tea.Model.
func (m *searchModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.PasteMsg:
		m.query += msg.Content
		m.applyFilter()
		return m, nil
	case tea.KeyPressMsg:
		switch msg.Keystroke() {
		case "esc", "ctrl+c":
			m.quitted = true
			return m, tea.Quit
		case "enter":
			if m.cursor == len(m.filtered) {
				m.selected = customModelSentinel
			} else if len(m.filtered) > 0 {
				m.selected = m.filtered[m.cursor].ID
			}
			return m, tea.Quit
		case "down", "ctrl+j", "ctrl+n":
			m.cursor = (m.cursor + 1) % m.optionCount()
		case "up", "ctrl+k", "ctrl+p":
			m.cursor = (m.cursor - 1 + m.optionCount()) % m.optionCount()
		case "backspace":
			m.query = trimLastRune(m.query)
			m.applyFilter()
		default:
			if msg.Key().Text != "" {
				m.query += msg.Key().Text
				m.applyFilter()
			}
		}
		return m, nil
	default:
		return m, nil
	}
}

// View implements tea.Model.
func (m *searchModel) View() tea.View {
	var b strings.Builder

	b.WriteString("\n")
	b.WriteString(renderPromptTitle("Select a model for " + m.providerName))
	b.WriteString("\n\n")

	b.WriteString(promptTextInset)
	if m.query == "" {
		b.WriteString(promptMutedStyle.Render("Type to search..."))
	} else {
		b.WriteString(m.query)
	}
	b.WriteString("\n")

	for i, model := range m.filtered {
		cursor := "  "
		if i == m.cursor {
			cursor = " "
		}
		label := modelLabel(model)
		if i == m.cursor {
			label = promptPickerStyle.Render(label)
		}
		b.WriteString(cursor)
		b.WriteString(label)
		b.WriteString("\n")
	}

	if len(m.filtered) == 0 {
		b.WriteString(promptErrorStyle.Render("  No matching models."))
		b.WriteString("\n")
	}
	customCursor := "  "
	if m.cursor == len(m.filtered) {
		customCursor = " "
	}
	customLabel := promptMutedStyle.Render("Custom")
	if m.cursor == len(m.filtered) {
		customLabel = promptPickerStyle.Render("Custom")
	}
	b.WriteString(customCursor)
	b.WriteString(customLabel)
	b.WriteString("\n")

	b.WriteString("\n")
	b.WriteString(renderHelp("", "↑↓", " navigate  ", "enter", " select  ", "esc", " cancel"))
	b.WriteString("\n")

	view := tea.NewView(b.String())
	view.AltScreen = true
	view.Cursor = tea.NewCursor(inputCursorX(m.query), inputLineY)
	return view
}

func modelLabel(model adapter.Model) string {
	if model.DisplayName == "" || model.DisplayName == model.ID {
		return model.ID
	}
	return model.DisplayName + "  " + model.ID
}

func (m *searchModel) selectedModel() adapter.Model {
	for _, model := range m.models {
		if model.ID == m.selected {
			return model
		}
	}
	return adapter.Model{ID: m.selected}
}
