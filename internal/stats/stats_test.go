package stats

import (
	"path/filepath"
	"testing"
	"time"
)

func TestAppendLoadAndSummarize(t *testing.T) {
	path := filepath.Join(t.TempDir(), "stats.jsonl")
	events := []Event{
		{Timestamp: time.Unix(1, 0), Command: "potaco gen", Operation: "generate", Provider: "openai", Model: "gpt-image-2", DurationMS: 1000, Success: true, Outputs: 2},
		{Timestamp: time.Unix(2, 0), Command: "potaco edit", Operation: "edit", Provider: "openai", Model: "gpt-image-2", DurationMS: 3000, Success: false, Error: "api"},
	}
	for _, event := range events {
		if err := Append(path, event); err != nil {
			t.Fatalf("append: %v", err)
		}
	}

	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(loaded) != 2 {
		t.Fatalf("loaded events = %d, want 2", len(loaded))
	}

	summary := Summarize(loaded, map[string]Price{
		"openai/gpt-image-2": {RequestUSD: 0.01, ImageUSD: 0.02},
	})
	if summary.Total != 2 || summary.Successes != 1 || summary.Errors != 1 {
		t.Fatalf("summary counts = %+v, want total=2 success=1 errors=1", summary)
	}
	if summary.AvgDuration != 2*time.Second {
		t.Fatalf("avg duration = %v, want 2s", summary.AvgDuration)
	}
	if summary.CostUSD != 0.05 {
		t.Fatalf("cost = %v, want 0.05", summary.CostUSD)
	}
	if len(summary.Recent) != 2 || summary.Recent[0].Command != "potaco edit" {
		t.Fatalf("recent = %+v, want newest first", summary.Recent)
	}
}

func TestCommandNameStopsAtFlags(t *testing.T) {
	got := CommandName([]string{"gen", "--prompt", "cat"})
	if got != "potaco gen" {
		t.Fatalf("CommandName = %q, want potaco gen", got)
	}
}
