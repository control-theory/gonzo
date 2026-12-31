package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func TestRenderDetailMessageWrapsAndHighlightsSearch(t *testing.T) {
	m := &DashboardModel{searchTerm: "error"}
	message := "request failed with error code 42 and then continued past the edge of the pane"

	rendered := m.renderDetailMessage(message, 20)

	lines := strings.Split(rendered, "\n")
	if len(lines) < 2 {
		t.Fatalf("expected the message to wrap, got %q", rendered)
	}
	for _, line := range lines {
		if lipgloss.Width(line) > 20 {
			t.Fatalf("line wider than the pane: %q", line)
		}
	}
	if !strings.Contains(rendered, "error") {
		t.Errorf("rendered message lost the search term: %q", rendered)
	}
	if !strings.Contains(rendered, "\x1b") {
		t.Errorf("search term was not highlighted: %q", rendered)
	}
}

func TestRenderDetailMessageKeepsHighlightWhenMatchCrossesTheWrap(t *testing.T) {
	m := &DashboardModel{searchTerm: "timeout"}
	message := "upstream timeout while calling billing"

	rendered := m.renderDetailMessage(message, 12)

	if !strings.Contains(rendered, "timeout") {
		t.Fatalf("wrapped message dropped the match: %q", rendered)
	}
	if !strings.Contains(rendered, "\x1b") {
		t.Errorf("match that crosses the wrap was not highlighted: %q", rendered)
	}
}

func TestFormatLogDetailsWrapsTheMessage(t *testing.T) {
	m := &DashboardModel{}
	entry := LogEntry{Severity: "INFO", Message: strings.Repeat("a", 30)}

	rendered := m.formatLogDetails(entry, 24)

	if !strings.Contains(rendered, "\n") {
		t.Fatalf("details message was not wrapped: %q", rendered)
	}
}
