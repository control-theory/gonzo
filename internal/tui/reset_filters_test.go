package tui

import (
	"regexp"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

type fakeK8sSource struct{ resets int }

func (f *fakeK8sSource) ListNamespaces() (map[string]bool, error)          { return nil, nil }
func (f *fakeK8sSource) ListPods(map[string]bool) (map[string]bool, error) { return nil, nil }
func (f *fakeK8sSource) UpdateFilter([]string, string, []string) error     { return nil }
func (f *fakeK8sSource) ResetFilter() error {
	f.resets++
	return nil
}

func TestResetAllFiltersKey(t *testing.T) {
	m := NewDashboardModel(100, time.Second, "", "", nil, false, false)
	src := &fakeK8sSource{}
	m.SetK8sSource(src)
	m.allLogEntries = append(m.allLogEntries, []LogEntry{
		{Severity: "ERROR", Message: "payment failed", Attributes: map[string]string{"k8s.namespace": "shop", "k8s.pod": "pay-1"}},
		{Severity: "INFO", Message: "cache warmed", Attributes: map[string]string{"k8s.namespace": "infra", "k8s.pod": "cache-1"}},
		{Severity: "INFO", Message: "payment ok", Attributes: map[string]string{"k8s.namespace": "shop", "k8s.pod": "pay-2"}},
	}...)

	// Narrow everything down: regex, search, severity and a k8s selection.
	m.filterInput.SetValue("payment")
	m.filterRegex = regexp.MustCompile("payment")
	m.searchTerm = "ok"
	m.searchInput.SetValue("ok")
	m.severityFilter["ERROR"] = false
	m.updateSeverityFilterActiveStatus()
	m.k8sNamespaces = map[string]bool{"shop": true, "infra": false}
	m.k8sPods = map[string]bool{"shop/pay-1": false, "shop/pay-2": true, "infra/cache-1": false}
	m.k8sFilterActive = true
	m.updateFilteredView()
	if len(m.logEntries) == len(m.allLogEntries) {
		t.Fatalf("setup: filters did not narrow the view (%d entries)", len(m.logEntries))
	}

	m.handleKeyPress(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'R'}})

	if m.filterRegex != nil || m.filterInput.Value() != "" || m.searchTerm != "" || m.searchInput.Value() != "" {
		t.Errorf("regex/search not cleared: regex=%v filter=%q search=%q", m.filterRegex, m.filterInput.Value(), m.searchTerm)
	}
	if m.severityFilterActive || !m.severityFilter["ERROR"] {
		t.Errorf("severity filter still active: %v", m.severityFilter)
	}
	if m.k8sFilterActive || len(m.k8sNamespaces) != 0 || len(m.k8sPods) != 0 {
		t.Errorf("k8s selection not reset: ns=%v pods=%v", m.k8sNamespaces, m.k8sPods)
	}
	if src.resets != 1 {
		t.Errorf("source filter reset %d times, want 1", src.resets)
	}
	if len(m.logEntries) != len(m.allLogEntries) {
		t.Errorf("view shows %d of %d entries after reset", len(m.logEntries), len(m.allLogEntries))
	}
}

func TestResetFiltersIgnoredBehindModals(t *testing.T) {
	for name, open := range map[string]func(*DashboardModel){
		"log viewer":      func(m *DashboardModel) { m.showLogViewerModal = true },
		"model selection": func(m *DashboardModel) { m.showModelSelectionModal = true },
		"what's new":      func(m *DashboardModel) { m.showWhatsNewModal = true },
		"k8s filter":      func(m *DashboardModel) { m.showK8sFilterModal = true },
		"columns":         func(m *DashboardModel) { m.showColumnConfigModal = true },
	} {
		m := NewDashboardModel(100, time.Second, "", "", nil, false, false)
		m.searchTerm = "ok"
		open(m)
		m.handleKeyPress(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'R'}})
		if m.searchTerm != "ok" {
			t.Errorf("%s: R cleared the filters behind the modal", name)
		}
	}
}
