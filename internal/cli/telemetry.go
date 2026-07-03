package cli

import (
	"context"
	"time"

	"github.com/ncxton/potaco/internal/stats"
	"github.com/spf13/cobra"
)

type telemetryKey struct{}

func startTelemetry(cmd *cobra.Command) {
	cmd.SetContext(context.WithValue(cmd.Context(), telemetryKey{}, time.Now()))
}

func recordSuccessfulCommand(cmd *cobra.Command) {
	if skipTelemetry(cmd) {
		return
	}
	start := telemetryStart(cmd)
	if start.IsZero() {
		start = time.Now()
	}
	recordStatsEvent(stats.Event{
		Command:    cmd.CommandPath(),
		Operation:  cmd.Name(),
		DurationMS: time.Since(start).Milliseconds(),
		Success:    true,
	})
}

func recordStatsEvent(event stats.Event) {
	if event.Command == "" {
		event.Command = "potaco"
	}
	if event.Timestamp.IsZero() {
		event.Timestamp = time.Now()
	}
	_ = stats.Append(stats.DefaultPath(), event)
}

func telemetryStart(cmd *cobra.Command) time.Time {
	if start, ok := cmd.Context().Value(telemetryKey{}).(time.Time); ok {
		return start
	}
	return time.Time{}
}

func skipTelemetry(cmd *cobra.Command) bool {
	for c := cmd; c != nil; c = c.Parent() {
		switch c.Name() {
		case "stats", "help", "completion":
			return true
		case "gen", "edit":
			return true
		}
	}
	return false
}
