package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/ncxton/potaco/internal/stats"
	"github.com/ncxton/potaco/internal/tui"
	"github.com/spf13/cobra"
)

var statsCmd = &cobra.Command{
	Use:   "stats",
	Short: "Show local command analytics",
	RunE:  runStats,
}

func init() {
	statsCmd.Flags().Bool("clear", false, "clear local stats history")
	statsCmd.Flags().Bool("no-prices", false, "skip OpenRouter pricing fetch")
	rootCmd.AddCommand(statsCmd)
}

func runStats(cmd *cobra.Command, args []string) error {
	if flagBool(cmd, "clear") {
		if err := stats.Clear(stats.DefaultPath()); err != nil {
			return configUserErr("Could not clear stats.", "Check that ~/.potaco/ is writable.", err)
		}
		renderSuccess(cmd.OutOrStdout(), "Stats cleared.")
		return nil
	}

	events, err := stats.Load(stats.DefaultPath())
	if err != nil {
		return configUserErr("Could not load stats.", "Check that ~/.potaco/stats.jsonl is readable.", err)
	}
	prices := map[string]stats.Price{}
	priceStatus := "OpenRouter pricing disabled"
	if !flagBool(cmd, "no-prices") {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if fetched, err := stats.FetchOpenRouterPrices(ctx, &http.Client{Timeout: 3 * time.Second}); err == nil {
			prices = fetched
			priceStatus = "OpenRouter pricing active"
		} else {
			priceStatus = "OpenRouter pricing unavailable"
		}
	}

	summary := stats.Summarize(events, prices)
	jsonMode, _ := cmd.Root().PersistentFlags().GetBool("json")
	if jsonMode {
		return printStatsJSON(cmd.OutOrStdout(), summary, priceStatus)
	}
	if !tui.IsInteractive() {
		printStatsText(cmd.OutOrStdout(), summary, priceStatus)
		return nil
	}
	program := tea.NewProgram(newStatsDashboard(summary, prices, priceStatus), tea.WithOutput(cmd.OutOrStdout()), tea.WithColorProfile(colorprofile.ANSI256))
	_, err = program.Run()
	return err
}

func printStatsJSON(out io.Writer, summary stats.Summary, priceStatus string) error {
	body := map[string]any{
		"total":            summary.Total,
		"successes":        summary.Successes,
		"errors":           summary.Errors,
		"avg_duration_ms":  summary.AvgDuration.Milliseconds(),
		"estimated_cost":   summary.CostUSD,
		"pricing_status":   priceStatus,
		"by_command":       statsBucketJSON(summary.ByCommand),
		"by_provider":      statsBucketJSON(summary.ByProvider),
		"recent_commands":  summary.Recent,
		"stats_file":       stats.DefaultPath(),
		"cost_is_estimate": true,
	}
	data, err := json.MarshalIndent(body, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal stats JSON: %w", err)
	}
	fmt.Fprintln(out, string(data))
	return nil
}

func statsBucketJSON(buckets []stats.Bucket) []map[string]any {
	out := make([]map[string]any, 0, len(buckets))
	for _, bucket := range buckets {
		out = append(out, map[string]any{
			"name":        bucket.Name,
			"count":       bucket.Count,
			"errors":      bucket.Errors,
			"duration_ms": bucket.DurationSum.Milliseconds(),
			"cost_usd":    bucket.CostUSD,
		})
	}
	return out
}

func printStatsText(out io.Writer, summary stats.Summary, priceStatus string) {
	fmt.Fprintln(out, "Potaco Stats")
	fmt.Fprintf(out, "Commands: %d  Success: %d  Errors: %d  Avg: %s  Estimated cost: $%.4f\n", summary.Total, summary.Successes, summary.Errors, formatDuration(summary.AvgDuration), summary.CostUSD)
	fmt.Fprintf(out, "Pricing: %s\n", priceStatus)
	fmt.Fprintln(out)
	fmt.Fprintln(out, "Top commands")
	for _, bucket := range firstBuckets(summary.ByCommand, 6) {
		fmt.Fprintf(out, "  %-18s %4d  errors:%d  cost:$%.4f\n", safeTerminalText(bucket.Name), bucket.Count, bucket.Errors, bucket.CostUSD)
	}
	fmt.Fprintln(out)
	fmt.Fprintln(out, "Providers")
	for _, bucket := range firstBuckets(summary.ByProvider, 6) {
		fmt.Fprintf(out, "  %-18s %4d  errors:%d  cost:$%.4f\n", displayProviderName(bucket.Name), bucket.Count, bucket.Errors, bucket.CostUSD)
	}
	fmt.Fprintln(out)
	fmt.Fprintln(out, "Recent")
	for _, event := range summary.Recent {
		status := "ok"
		if !event.Success {
			status = "err"
		}
		fmt.Fprintf(out, "  %-8s %-18s %-12s %-24s %s\n", status, safeTerminalText(event.Command), displayProviderName(event.Provider), safeTerminalText(event.Model), formatDuration(time.Duration(event.DurationMS)*time.Millisecond))
	}
}

func firstBuckets(buckets []stats.Bucket, limit int) []stats.Bucket {
	if len(buckets) <= limit {
		return buckets
	}
	return buckets[:limit]
}

func formatDuration(d time.Duration) string {
	if d <= 0 {
		return "0ms"
	}
	if d < time.Second {
		return fmt.Sprintf("%dms", d.Milliseconds())
	}
	return d.Round(100 * time.Millisecond).String()
}
