package tui

import (
	"strings"
	"testing"
)

func TestFormatLogEntryKeepsMultilineAttributeOnOneLine(t *testing.T) {
	m := &DashboardModel{
		columnMaxWidths: make(map[string]int),
		activeColumns: []ColumnConfig{
			{Key: "severity", Label: "Severity", Enabled: true},
			{Key: "args", Label: "Args", Enabled: true},
			{Key: "message", Label: "Message", Enabled: true},
		},
	}
	entry := LogEntry{
		Severity:   "INFO",
		Message:    "status",
		Attributes: map[string]string{"args": "{\n    \"cmd\": \"zli\",\r\n\t\"sub\": \"status\"\n}"},
	}

	widths := m.calculateColumnWidths([]LogEntry{entry})
	line := m.formatLogEntry(entry, 200, false, widths, 0)

	if strings.ContainsAny(line, "\n\r\t") {
		t.Fatalf("formatted log line contains line breaks or tabs: %q", line)
	}
	if !strings.Contains(line, `"cmd": "zli"`) {
		t.Errorf("expected attribute content in line, got %q", line)
	}
}
