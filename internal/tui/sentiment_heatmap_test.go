package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestSentimentHeatmapKey(t *testing.T) {
	m := &DashboardModel{}
	m.SetSentimentHeatmapSource(func() string { return "checkout │++-\n" })

	m.handleKeyPress(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'H'}})
	if !m.showModal || m.modalTitle != "Sentiment Heatmap" {
		t.Fatalf("H: showModal=%v title=%q", m.showModal, m.modalTitle)
	}
	if !strings.Contains(m.modalContent, "checkout │++-") {
		t.Errorf("content = %q", m.modalContent)
	}

	m.handleKeyPress(tea.KeyMsg{Type: tea.KeyEsc})
	if m.showModal || m.modalTitle != "" {
		t.Errorf("esc: showModal=%v title=%q, want closed and title cleared", m.showModal, m.modalTitle)
	}
}
