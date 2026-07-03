package stats

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type Event struct {
	Timestamp  time.Time `json:"timestamp"`
	Command    string    `json:"command"`
	Operation  string    `json:"operation,omitempty"`
	Provider   string    `json:"provider,omitempty"`
	Model      string    `json:"model,omitempty"`
	DurationMS int64     `json:"duration_ms"`
	Success    bool      `json:"success"`
	Error      string    `json:"error,omitempty"`
	Outputs    int       `json:"outputs,omitempty"`
	DryRun     bool      `json:"dry_run,omitempty"`
}

type Price struct {
	ID         string
	Name       string
	RequestUSD float64
	ImageUSD   float64
}

type Summary struct {
	Total       int
	Successes   int
	Errors      int
	AvgDuration time.Duration
	CostUSD     float64
	ByCommand   []Bucket
	ByProvider  []Bucket
	Recent      []Event
}

type Bucket struct {
	Name        string
	Count       int
	Errors      int
	DurationSum time.Duration
	CostUSD     float64
}

func DefaultPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(".potaco", "stats.jsonl")
	}
	return filepath.Join(home, ".potaco", "stats.jsonl")
}

func CommandName(args []string) string {
	parts := []string{"potaco"}
	for _, arg := range args {
		if strings.HasPrefix(arg, "-") {
			break
		}
		if strings.TrimSpace(arg) == "" {
			continue
		}
		parts = append(parts, arg)
	}
	return strings.Join(parts, " ")
}

func Append(path string, event Event) error {
	if event.Timestamp.IsZero() {
		event.Timestamp = time.Now()
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return fmt.Errorf("create stats dir: %w", err)
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		return fmt.Errorf("open stats: %w", err)
	}
	defer f.Close()
	if err := json.NewEncoder(f).Encode(event); err != nil {
		return fmt.Errorf("write stats: %w", err)
	}
	return nil
}

func Load(path string) ([]Event, error) {
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("open stats: %w", err)
	}
	defer f.Close()

	var events []Event
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var event Event
		if err := json.Unmarshal([]byte(line), &event); err != nil {
			return nil, fmt.Errorf("decode stats event: %w", err)
		}
		events = append(events, event)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read stats: %w", err)
	}
	return events, nil
}

func Clear(path string) error {
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("clear stats: %w", err)
	}
	return nil
}

func Summarize(events []Event, prices map[string]Price) Summary {
	summary := Summary{Total: len(events)}
	commandBuckets := map[string]*Bucket{}
	providerBuckets := map[string]*Bucket{}
	var durationSum time.Duration
	for _, event := range events {
		if event.Success {
			summary.Successes++
		} else {
			summary.Errors++
		}
		duration := time.Duration(event.DurationMS) * time.Millisecond
		durationSum += duration
		cost := EstimateCost(event, prices)
		summary.CostUSD += cost
		addBucket(commandBuckets, event.Command, event, duration, cost)
		addBucket(providerBuckets, providerBucketName(event.Provider), event, duration, cost)
	}
	if summary.Total > 0 {
		summary.AvgDuration = durationSum / time.Duration(summary.Total)
	}
	summary.ByCommand = sortedBuckets(commandBuckets)
	summary.ByProvider = sortedBuckets(providerBuckets)
	summary.Recent = recentEvents(events, 10)
	return summary
}

func EstimateCost(event Event, prices map[string]Price) float64 {
	if event.DryRun || !event.Success || event.Model == "" {
		return 0
	}
	price, ok := matchPrice(event.Model, prices)
	if !ok {
		return 0
	}
	outputs := event.Outputs
	if outputs <= 0 {
		outputs = 1
	}
	return price.RequestUSD + price.ImageUSD*float64(outputs)
}

func matchPrice(model string, prices map[string]Price) (Price, bool) {
	if prices == nil {
		return Price{}, false
	}
	if price, ok := prices[model]; ok {
		return price, true
	}
	suffix := modelSuffix(model)
	for id, price := range prices {
		if modelSuffix(id) == suffix {
			return price, true
		}
	}
	return Price{}, false
}

func addBucket(buckets map[string]*Bucket, name string, event Event, duration time.Duration, cost float64) {
	if name == "" {
		name = "unknown"
	}
	bucket := buckets[name]
	if bucket == nil {
		bucket = &Bucket{Name: name}
		buckets[name] = bucket
	}
	bucket.Count++
	if !event.Success {
		bucket.Errors++
	}
	bucket.DurationSum += duration
	bucket.CostUSD += cost
}

func sortedBuckets(buckets map[string]*Bucket) []Bucket {
	out := make([]Bucket, 0, len(buckets))
	for _, bucket := range buckets {
		out = append(out, *bucket)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count == out[j].Count {
			return out[i].Name < out[j].Name
		}
		return out[i].Count > out[j].Count
	})
	return out
}

func recentEvents(events []Event, limit int) []Event {
	if len(events) <= limit {
		out := append([]Event(nil), events...)
		reverseEvents(out)
		return out
	}
	out := append([]Event(nil), events[len(events)-limit:]...)
	reverseEvents(out)
	return out
}

func reverseEvents(events []Event) {
	for i, j := 0, len(events)-1; i < j; i, j = i+1, j-1 {
		events[i], events[j] = events[j], events[i]
	}
}

func providerBucketName(provider string) string {
	if provider == "" {
		return "unknown"
	}
	return provider
}

func modelSuffix(model string) string {
	model = strings.ToLower(strings.TrimSpace(model))
	if idx := strings.LastIndex(model, "/"); idx >= 0 {
		return model[idx+1:]
	}
	return model
}
