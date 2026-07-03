package cli

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/ncxton/potaco/internal/stats"
)

func TestStatsCommandExists(t *testing.T) {
	found := false
	for _, cmd := range rootCmd.Commands() {
		if cmd.Name() == "stats" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("root command should have stats subcommand")
	}
}

func TestStatsNonInteractiveShowsSummary(t *testing.T) {
	resetRootCmdFlags(t)
	resetStatsCmdFlags(t)
	t.Cleanup(func() { resetStatsCmdFlags(t) })
	t.Setenv("HOME", t.TempDir())
	seedStatsEvent(t, stats.Event{Timestamp: time.Unix(1, 0), Command: "potaco gen", Operation: "generate", Provider: "openai", Model: "gpt-image-2", DurationMS: 1200, Success: true, Outputs: 1})

	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetErr(&buf)
	rootCmd.SetArgs([]string{"stats", "--non-interactive", "--no-prices"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("stats: %v", err)
	}

	output := buf.String()
	for _, want := range []string{"Potaco Stats", "Commands: 1", "Estimated cost:", "potaco gen", "openai"} {
		if !strings.Contains(output, want) {
			t.Fatalf("stats output missing %q:\n%s", want, output)
		}
	}
}

func TestStatsTextSanitizesTerminalControls(t *testing.T) {
	var buf bytes.Buffer
	summary := stats.Summary{
		Total: 1,
		ByCommand: []stats.Bucket{
			{Name: "potaco\x1b[0m gen", Count: 1},
		},
		ByProvider: []stats.Bucket{
			{Name: "evil\x1b]0;title\aprovider", Count: 1},
		},
		Recent: []stats.Event{
			{Command: "potaco\nedit", Provider: "evil\x1b[31mprovider", Model: "model\rname", Success: true},
		},
	}

	printStatsText(&buf, summary, "pricing")

	output := buf.String()
	if strings.ContainsAny(output, "\x1b\a\r") {
		t.Fatalf("stats output contains terminal controls: %q", output)
	}
	for _, want := range []string{"potaco gen", "evilprovider", "potaco edit", "model name"} {
		if !strings.Contains(output, want) {
			t.Fatalf("stats output missing sanitized text %q:\n%s", want, output)
		}
	}
}

func TestStatsJSON(t *testing.T) {
	resetRootCmdFlags(t)
	resetStatsCmdFlags(t)
	t.Cleanup(func() { resetStatsCmdFlags(t) })
	t.Setenv("HOME", t.TempDir())
	seedStatsEvent(t, stats.Event{Timestamp: time.Unix(1, 0), Command: "potaco gen", Operation: "generate", Provider: "openai", Model: "gpt-image-2", DurationMS: 1200, Success: true, Outputs: 1})

	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetErr(&buf)
	rootCmd.SetArgs([]string{"--json", "stats", "--non-interactive", "--no-prices"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("stats --json: %v", err)
	}

	var body map[string]any
	if err := json.Unmarshal(buf.Bytes(), &body); err != nil {
		t.Fatalf("decode json: %v\n%s", err, buf.String())
	}
	if body["total"] != float64(1) {
		t.Fatalf("total = %v, want 1", body["total"])
	}
}

func TestStatsClear(t *testing.T) {
	resetRootCmdFlags(t)
	resetStatsCmdFlags(t)
	t.Cleanup(func() { resetStatsCmdFlags(t) })
	t.Setenv("HOME", t.TempDir())
	seedStatsEvent(t, stats.Event{Timestamp: time.Unix(1, 0), Command: "potaco gen", Success: true})

	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetErr(&buf)
	rootCmd.SetArgs([]string{"stats", "--clear", "--non-interactive"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("stats --clear: %v", err)
	}
	if !strings.Contains(buf.String(), iconSuccess+" Stats cleared.") {
		t.Fatalf("clear output = %q", buf.String())
	}
	events, err := stats.Load(stats.DefaultPath())
	if err != nil {
		t.Fatalf("load stats: %v", err)
	}
	if len(events) != 0 {
		t.Fatalf("events after clear = %d, want 0", len(events))
	}
}

func TestGenDryRunRecordsStatsEvent(t *testing.T) {
	setupAuthProvider(t, "sk-test")
	resetGenCmdFlags(t)
	t.Cleanup(func() { resetGenCmdFlags(t) })

	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetErr(&buf)
	rootCmd.SetArgs([]string{"gen", "--prompt", "stats", "--dry-run"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("gen --dry-run: %v", err)
	}

	events, err := stats.Load(stats.DefaultPath())
	if err != nil {
		t.Fatalf("load stats: %v", err)
	}
	for _, event := range events {
		if event.Operation == "generate" && event.Provider == "openai" && event.Model == "gpt-image-2" && event.Success && event.DryRun {
			return
		}
	}
	t.Fatalf("missing generate stats event: %+v", events)
}

func TestRootRecordsSuccessfulCommandStatsEvent(t *testing.T) {
	resetRootCmdFlags(t)
	resetAuthAddFlags(t)
	t.Setenv("HOME", t.TempDir())
	t.Setenv("POTACO_API_KEY", "")
	t.Setenv("POTACO_BASE_URL", "")

	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetErr(&buf)
	rootCmd.SetArgs([]string{"auth", "list"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("auth list: %v", err)
	}

	events, err := stats.Load(stats.DefaultPath())
	if err != nil {
		t.Fatalf("load stats: %v", err)
	}
	if len(events) != 1 || events[0].Command != "potaco auth list" || !events[0].Success {
		t.Fatalf("events = %+v, want auth list success", events)
	}
}

func seedStatsEvent(t *testing.T, event stats.Event) {
	t.Helper()
	if err := stats.Append(stats.DefaultPath(), event); err != nil {
		t.Fatalf("seed stats: %v", err)
	}
}

func resetStatsCmdFlags(t *testing.T) {
	t.Helper()
	for _, name := range []string{"clear", "no-prices"} {
		flag := statsCmd.Flags().Lookup(name)
		if flag == nil {
			continue
		}
		_ = flag.Value.Set(flag.DefValue)
		flag.Changed = false
	}
}
