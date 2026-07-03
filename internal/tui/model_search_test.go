package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/ncxton/potaco/internal/adapter"
)

func TestSearchModelViewIncludesStyledTitleAndBadgeText(t *testing.T) {
	models := []adapter.Model{
		{ID: "gpt-image-1", DisplayName: "GPT Image", SupportsEdit: true},
	}
	m := newSearchModel("openai", models)

	view := m.View().Content
	if !strings.Contains(view, "Select a model for openai") {
		t.Fatalf("view missing title:\n%s", view)
	}
	if strings.Contains(view, "> Type to search") {
		t.Fatalf("search filter should not show picker marker:\n%s", view)
	}
	if !strings.Contains(view, " ") || strings.Contains(view, "> gpt-image-1") {
		t.Fatalf("model list should use Nerd Font picker cursor:\n%s", view)
	}
	if strings.Contains(view, "[edit]") {
		t.Fatalf("view should not show discovered edit badge:\n%s", view)
	}
}

func TestNewSearchModel(t *testing.T) {
	models := []adapter.Model{
		{ID: "gpt-image-2", DisplayName: "GPT Image 2", SupportsEdit: true},
		{ID: "flux-pro", DisplayName: "Flux Pro"},
		{ID: "flux-schnell", DisplayName: "Flux Schnell"},
	}
	m := newSearchModel("openai", models)

	if len(m.models) != 3 {
		t.Errorf("expected 3 models, got %d", len(m.models))
	}
	if len(m.filtered) != 3 {
		t.Errorf("expected 3 filtered models initially, got %d", len(m.filtered))
	}
	if m.cursor != 0 {
		t.Errorf("expected cursor at 0, got %d", m.cursor)
	}
}

func TestSearchFilterByID(t *testing.T) {
	models := []adapter.Model{
		{ID: "gpt-image-2", DisplayName: "GPT Image 2"},
		{ID: "flux-pro", DisplayName: "Flux Pro"},
		{ID: "flux-schnell", DisplayName: "Flux Schnell"},
	}
	m := newSearchModel("openai", models)
	m.query = "gpt"

	m.applyFilter()

	if len(m.filtered) != 1 {
		t.Fatalf("expected 1 filtered model, got %d", len(m.filtered))
	}
	if m.filtered[0].ID != "gpt-image-2" {
		t.Errorf("expected gpt-image-2, got %s", m.filtered[0].ID)
	}
}

func TestSearchFilterByDisplayName(t *testing.T) {
	models := []adapter.Model{
		{ID: "gpt-image-2", DisplayName: "GPT Image 2"},
		{ID: "flux-pro", DisplayName: "Flux Pro"},
		{ID: "flux-schnell", DisplayName: "Flux Schnell"},
	}
	m := newSearchModel("openai", models)
	m.query = "flux"

	m.applyFilter()

	if len(m.filtered) != 2 {
		t.Fatalf("expected 2 filtered models, got %d", len(m.filtered))
	}
	if m.filtered[0].ID != "flux-pro" {
		t.Errorf("expected flux-pro, got %s", m.filtered[0].ID)
	}
}

func TestSearchFilterCaseInsensitive(t *testing.T) {
	models := []adapter.Model{
		{ID: "GPT-Image-2", DisplayName: "GPT Image 2"},
		{ID: "flux-pro", DisplayName: "Flux Pro"},
	}
	m := newSearchModel("openai", models)
	m.query = "gpt"

	m.applyFilter()

	if len(m.filtered) != 1 {
		t.Fatalf("expected 1 filtered model (case-insensitive), got %d", len(m.filtered))
	}
}

func TestSearchFilterEmptyShowsAll(t *testing.T) {
	models := []adapter.Model{
		{ID: "gpt-image-2", DisplayName: "GPT Image 2"},
		{ID: "flux-pro", DisplayName: "Flux Pro"},
	}
	m := newSearchModel("openai", models)
	m.query = ""

	m.applyFilter()

	if len(m.filtered) != 2 {
		t.Errorf("expected 2 filtered when query empty, got %d", len(m.filtered))
	}
}

func TestSearchFilterNoMatch(t *testing.T) {
	models := []adapter.Model{
		{ID: "gpt-image-2", DisplayName: "GPT Image 2"},
	}
	m := newSearchModel("openai", models)
	m.query = "xyz123"

	m.applyFilter()

	if len(m.filtered) != 0 {
		t.Errorf("expected 0 filtered models, got %d", len(m.filtered))
	}
	if !strings.Contains(m.View().Content, "Custom") {
		t.Fatal("custom option should remain visible when no discovered model matches")
	}
}

func TestSearchCursorClampsToFiltered(t *testing.T) {
	models := []adapter.Model{
		{ID: "gpt-image-2", DisplayName: "GPT Image 2"},
		{ID: "flux-pro", DisplayName: "Flux Pro"},
		{ID: "flux-schnell", DisplayName: "Flux Schnell"},
	}
	m := newSearchModel("openai", models)
	m.cursor = 2 // at last item

	// Filter to only 1 item
	m.query = "schnell"
	m.applyFilter()

	// applyFilter clamps to the last visible option, which is Custom.
	if m.cursor != 1 {
		t.Errorf("expected cursor clamped to Custom at 1, got %d", m.cursor)
	}
}

func TestSearchEscQuits(t *testing.T) {
	models := []adapter.Model{
		{ID: "gpt-image-2", DisplayName: "GPT Image 2"},
	}
	m := newSearchModel("openai", models)

	_, cmd := m.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyEsc}))

	if !m.quitted {
		t.Error("expected quitted=true after Esc")
	}
	if cmd == nil {
		t.Error("expected non-nil cmd (tea.Quit)")
	}
}

func TestSearchEnterSelects(t *testing.T) {
	models := []adapter.Model{
		{ID: "gpt-image-2", DisplayName: "GPT Image 2"},
		{ID: "flux-pro", DisplayName: "Flux Pro"},
	}
	m := newSearchModel("openai", models)

	_, cmd := m.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyEnter}))

	if cmd == nil {
		t.Error("expected non-nil cmd (tea.Quit)")
	}
	// Note: cursor stays at 0 when filter is non-empty and unchanged.
	// Update returns the current state before selection assignment completes.
	// The first filtered model is gpt-image-2.
	if m.selected != "gpt-image-2" {
		t.Errorf("expected selected gpt-image-2, got %q", m.selected)
	}
}

func TestSearchArrowDownMovesCursor(t *testing.T) {
	models := []adapter.Model{
		{ID: "gpt-image-2", DisplayName: "GPT Image 2"},
		{ID: "flux-pro", DisplayName: "Flux Pro"},
		{ID: "flux-schnell", DisplayName: "Flux Schnell"},
	}
	m := newSearchModel("openai", models)
	m.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyDown}))
	if m.cursor != 1 {
		t.Errorf("expected cursor at 1, got %d", m.cursor)
	}
	m.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyDown}))
	if m.cursor != 2 {
		t.Errorf("expected cursor at 2, got %d", m.cursor)
	}
	m.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyDown}))
	if m.cursor != 3 {
		t.Errorf("expected cursor at Custom row 3, got %d", m.cursor)
	}
	// Wrap after Custom.
	m.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyDown}))
	if m.cursor != 0 {
		t.Errorf("expected cursor to wrap to 0, got %d", m.cursor)
	}
}

func TestSearchKeyboardFilteringAndNavigationWithBubbleTeaV2(t *testing.T) {
	models := []adapter.Model{
		{ID: "gpt-image-2", DisplayName: "GPT Image 2"},
		{ID: "flux-pro", DisplayName: "Flux Pro"},
		{ID: "flux-schnell", DisplayName: "Flux Schnell"},
	}
	m := newSearchModel("openai", models)

	m.Update(tea.KeyPressMsg(tea.Key{Text: "flux", Code: tea.KeyExtended}))
	if m.query != "flux" {
		t.Fatalf("query = %q, want flux", m.query)
	}
	if len(m.filtered) != 2 {
		t.Fatalf("filtered length = %d, want 2", len(m.filtered))
	}

	m.Update(tea.KeyPressMsg(tea.Key{Code: 'n', Mod: tea.ModCtrl}))
	if m.cursor != 1 {
		t.Fatalf("ctrl+n cursor = %d, want 1", m.cursor)
	}

	m.Update(tea.KeyPressMsg(tea.Key{Code: 'j', Mod: tea.ModCtrl}))
	if m.cursor != 2 {
		t.Fatalf("ctrl+j should move cursor to custom row 2, got %d", m.cursor)
	}

	m.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyUp}))
	if m.cursor != 1 {
		t.Fatalf("up should wrap cursor to 1, got %d", m.cursor)
	}

	m.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyBackspace}))
	if m.query != "flu" {
		t.Fatalf("backspace query = %q, want flu", m.query)
	}
}

func TestSearchHandlesPasteAndShowsCursor(t *testing.T) {
	models := []adapter.Model{
		{ID: "gpt-image-2", DisplayName: "GPT Image 2"},
		{ID: "flux-pro", DisplayName: "Flux Pro"},
	}
	m := newSearchModel("openai", models)

	m.Update(tea.PasteMsg{Content: "flux"})

	if m.query != "flux" {
		t.Fatalf("query = %q, want pasted filter", m.query)
	}
	if len(m.filtered) != 1 || m.filtered[0].ID != "flux-pro" {
		t.Fatalf("filtered = %#v, want only flux-pro", m.filtered)
	}
	if m.View().Cursor == nil {
		t.Fatal("search view should expose a cursor")
	}
	if !m.View().AltScreen {
		t.Fatal("search view should use alternate screen")
	}
}
