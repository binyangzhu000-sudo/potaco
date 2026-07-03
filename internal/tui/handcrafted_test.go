package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTUIDoesNotUsePrebuiltPromptComponents(t *testing.T) {
	huhImport := `"github.com/charmbracelet/` + `huh"`
	bubblesImport := `"github.com/charmbracelet/` + `bubbles/`
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("read tui package: %v", err)
	}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") {
			continue
		}
		data, err := os.ReadFile(filepath.Clean(entry.Name()))
		if err != nil {
			t.Fatalf("read %s: %v", entry.Name(), err)
		}
		source := string(data)
		if strings.Contains(source, huhImport) {
			t.Fatalf("%s imports huh prebuilt prompts", entry.Name())
		}
		if strings.Contains(source, bubblesImport) {
			t.Fatalf("%s imports bubbles prebuilt components", entry.Name())
		}
	}
}
