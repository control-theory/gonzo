package tui

import (
	"regexp"
	"slices"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

type fakeK8sSource struct{ namespaces, pods []string }

func (f *fakeK8sSource) ListNamespaces() (map[string]bool, error)          { return nil, nil }
func (f *fakeK8sSource) ListPods(map[string]bool) (map[string]bool, error) { return nil, nil }
func (f *fakeK8sSource) UpdateFilter(ns []string, _ string, pods []string) error {
	f.namespaces, f.pods = ns, pods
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
	if m.k8sFilterActive || !m.k8sNamespaces["infra"] || !m.k8sPods["shop/pay-1"] {
		t.Errorf("k8s selection not reset: ns=%v pods=%v", m.k8sNamespaces, m.k8sPods)
	}
	slices.Sort(src.namespaces)
	if !slices.Equal(src.namespaces, []string{"infra", "shop"}) || len(src.pods) != 3 {
		t.Errorf("source filter = %v / %v, want every known namespace and pod", src.namespaces, src.pods)
	}
	if len(m.logEntries) != len(m.allLogEntries) {
		t.Errorf("view shows %d of %d entries after reset", len(m.logEntries), len(m.allLogEntries))
	}
}
