package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/ncxton/potaco/internal/adapter"
)

func TestSearchModelViewShowsDisplayNameBeforeIDAndCustomBottom(t *testing.T) {
	models := []adapter.Model{
		{ID: "gpt-image-2", DisplayName: "GPT Image 2"},
	}
	m := newSearchModel("openai", models)

	view := m.View().Content
	if !strings.Contains(view, "GPT Image 2  gpt-image-2") {
		t.Fatalf("view should prefer display name before id:\n%s", view)
	}
	customIdx := strings.LastIndex(view, "Custom")
	modelIdx := strings.Index(view, "GPT Image 2")
	if customIdx < modelIdx {
		t.Fatalf("custom option should render after discovered models:\n%s", view)
	}
}

func TestSearchEnterSelectsCustomOption(t *testing.T) {
	models := []adapter.Model{
		{ID: "gpt-image-2", DisplayName: "GPT Image 2"},
	}
	m := newSearchModel("openai", models)
	m.cursor = 1

	_, cmd := m.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyEnter}))

	if cmd == nil {
		t.Error("expected non-nil cmd (tea.Quit)")
	}
	if m.selected != customModelSentinel {
		t.Errorf("selected = %q, want custom sentinel", m.selected)
	}
}
