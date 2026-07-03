package cli

import (
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/ncxton/potaco/internal/stats"
)

type statsDashboard struct {
	summary     stats.Summary
	prices      map[string]stats.Price
	priceStatus string
	activePanel int
	width       int
	height      int
	status      string
}

var (
	statsTitleStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("42"))
	statsMutedStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	statsPanelStyle  = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(0, 1)
	statsActiveStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("42")).Bold(true)
)

func newStatsDashboard(summary stats.Summary, prices map[string]stats.Price, priceStatus string) statsDashboard {
	return statsDashboard{summary: summary, prices: prices, priceStatus: priceStatus, width: 100, height: 32}
}

func (m statsDashboard) Init() tea.Cmd {
	return nil
}

func (m statsDashboard) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	case tea.KeyPressMsg:
		switch msg.Keystroke() {
		case "q", "esc", "ctrl+c":
			return m, tea.Quit
		case "tab":
			m.activePanel = (m.activePanel + 1) % 3
		case "r":
			events, err := stats.Load(stats.DefaultPath())
			if err != nil {
				m.status = iconWarning + " could not refresh stats"
				return m, nil
			}
			m.summary = stats.Summarize(events, m.prices)
			m.status = iconSuccess + " refreshed"
		case "c":
			if err := stats.Clear(stats.DefaultPath()); err != nil {
				m.status = iconWarning + " could not clear stats"
				return m, nil
			}
			m.summary = stats.Summary{}
			m.status = iconSuccess + " cleared"
		}
	}
	return m, nil
}

func (m statsDashboard) View() tea.View {
	width := m.width
	if width <= 0 {
		width = 100
	}
	panelBodyWidth := max(1, width-4)
	panelWidth := max(1, (width-12)/3)
	header := statsTitleStyle.Render("Potaco Stats") + statsMutedStyle.Render("  "+m.priceStatus)
	if m.status != "" {
		header += "  " + m.renderStatus()
	}
	summary := m.panel(0, panelWidth, m.summaryPanel())
	commands := m.panel(1, panelWidth, m.commandPanel())
	providers := m.panel(2, panelWidth, m.providerPanel())
	topBody := lipgloss.JoinHorizontal(lipgloss.Top, summary, "  ", commands, "  ", providers)
	if width < 72 {
		summary = m.panel(0, panelBodyWidth, m.summaryPanel())
		commands = m.panel(1, panelBodyWidth, m.commandPanel())
		providers = m.panel(2, panelBodyWidth, m.providerPanel())
		topBody = strings.Join([]string{summary, commands, providers}, "\n")
	}
	top := statsPanelStyle.Width(panelBodyWidth).Render(topBody)
	recent := statsPanelStyle.Width(panelBodyWidth).Render(m.recentPanel(max(1, width-8)))
	help := statsMutedStyle.Render("tab focus  r refresh  c clear  q/ctrl+c close")
	view := tea.NewView(strings.Join([]string{header, top, recent, help}, "\n"))
	view.AltScreen = true
	return view
}

func (m statsDashboard) renderStatus() string {
	if strings.HasPrefix(m.status, iconSuccess) {
		return successStyle.Render(m.status)
	}
	return warnStyle.Render(m.status)
}

func (m statsDashboard) panel(index, width int, body string) string {
	body = padLines(body, 6)
	style := lipgloss.NewStyle().Width(width)
	if m.activePanel == index {
		style = statsActiveStyle.Width(width)
	}
	return style.Render(body)
}

func (m statsDashboard) summaryPanel() string {
	return strings.Join([]string{
		statsTitleStyle.Render("Overview"),
		fmt.Sprintf("Commands       %d", m.summary.Total),
		fmt.Sprintf("Success        %d", m.summary.Successes),
		fmt.Sprintf("Errors         %d", m.summary.Errors),
		fmt.Sprintf("Avg duration   %s", formatDuration(m.summary.AvgDuration)),
		fmt.Sprintf("Est. cost      $%.4f", m.summary.CostUSD),
	}, "\n")
}

func (m statsDashboard) commandPanel() string {
	lines := []string{statsTitleStyle.Render("Commands")}
	for _, bucket := range firstBuckets(m.summary.ByCommand, 6) {
		lines = append(lines, fmt.Sprintf("%-14s %4d  err %d", shortText(safeTerminalText(bucket.Name), 14), bucket.Count, bucket.Errors))
	}
	if len(lines) == 1 {
		lines = append(lines, statsMutedStyle.Render("No command data"))
	}
	return strings.Join(lines, "\n")
}

func (m statsDashboard) providerPanel() string {
	lines := []string{statsTitleStyle.Render("Providers")}
	for _, bucket := range firstBuckets(m.summary.ByProvider, 6) {
		lines = append(lines, fmt.Sprintf("%-14s %4d  $%.3f", shortText(displayProviderName(bucket.Name), 14), bucket.Count, bucket.CostUSD))
	}
	if len(lines) == 1 {
		lines = append(lines, statsMutedStyle.Render("No provider data"))
	}
	return strings.Join(lines, "\n")
}

func (m statsDashboard) recentPanel(width int) string {
	lines := []string{statsTitleStyle.Render("Recent commands")}
	if len(m.summary.Recent) == 0 {
		return strings.Join(append(lines, statsMutedStyle.Render("No command history yet")), "\n")
	}
	lines = append(lines, fmt.Sprintf("%-5s %-16s %-12s %-24s %8s", "state", "command", "provider", "model", "time"))
	for _, event := range m.summary.Recent {
		state := "ok"
		if !event.Success {
			state = "err"
		}
		line := fmt.Sprintf("%-5s %-16s %-12s %-24s %8s", state, shortText(safeTerminalText(event.Command), 16), shortText(displayProviderName(event.Provider), 12), shortText(safeTerminalText(event.Model), 24), formatDuration(time.Duration(event.DurationMS)*time.Millisecond))
		lines = append(lines, shortText(line, width))
	}
	return strings.Join(lines, "\n")
}

func shortText(value string, limit int) string {
	if limit <= 0 || lipgloss.Width(value) <= limit {
		return value
	}
	if limit <= 1 {
		return "."
	}
	runes := []rune(value)
	for len(runes) > 0 && lipgloss.Width(string(runes))+3 > limit {
		runes = runes[:len(runes)-1]
	}
	return string(runes) + "..."
}

func padLines(value string, count int) string {
	lines := strings.Split(value, "\n")
	for len(lines) < count {
		lines = append(lines, "")
	}
	return strings.Join(lines, "\n")
}
