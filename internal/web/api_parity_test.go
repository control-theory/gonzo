package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/control-theory/gonzo/internal/engine"
	"github.com/control-theory/gonzo/internal/tui"
)

func parityServer() *Server {
	eng := engine.NewEngine(100, nil, nil, false)
	base := time.Unix(1700000000, 0)
	logs := []tui.LogEntry{
		{Severity: "ERROR", Message: "payment 4411 failed", Attributes: map[string]string{"k8s.namespace": "shop", "k8s.pod": "pay-1"}},
		{Severity: "ERROR", Message: "payment 9102 failed", Attributes: map[string]string{"k8s.namespace": "shop", "k8s.pod": "pay-2"}},
		{Severity: "INFO", Message: "cache warmed in 12ms", Attributes: map[string]string{"k8s.namespace": "infra", "k8s.pod": "cache-1"}},
		{Severity: "INFO", Message: "cache warmed in 15ms", Attributes: map[string]string{"k8s.namespace": "infra", "k8s.pod": "cache-1"}},
	}
	for i, l := range logs {
		l.Timestamp = base.Add(time.Duration(i) * time.Minute)
		eng.Ingest(l)
	}
	return NewServer(eng, nil, "test", nil)
}

func getJSON(t *testing.T, h http.HandlerFunc, target string, out any) {
	t.Helper()
	rec := httptest.NewRecorder()
	h(rec, httptest.NewRequest(http.MethodGet, target, nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("%s: status %d", target, rec.Code)
	}
	if err := json.Unmarshal(rec.Body.Bytes(), out); err != nil {
		t.Fatalf("%s: %v", target, err)
	}
}

func TestLogsFilters(t *testing.T) {
	srv := parityServer()
	cases := map[string]int{
		"/api/logs?search=payment%20%5Cd%2B&regex=1": 2, // payment \d+
		"/api/logs?search=payment%20%5Cd%2B":         0, // same text, literal
		"/api/logs?search=%5B&regex=1":               0, // invalid regex falls back to literal "["
		"/api/logs?namespace=shop":                   2,
		"/api/logs?namespace=shop,infra":             4,
		"/api/logs?pod=cache-1":                      2,
		"/api/logs?namespace=shop&pod=pay-2":         1,
		"/api/logs?start=1700000060&end=1700000120":  2,
	}
	for target, want := range cases {
		var got []engine.LogSample
		getJSON(t, srv.handleLogs, target, &got)
		if len(got) != want {
			t.Errorf("%s: %d logs, want %d", target, len(got), want)
		}
	}
}

func TestPatternsFollowFilters(t *testing.T) {
	srv := parityServer()

	var groups []engine.PatternGroup
	getJSON(t, srv.handlePatterns, "/api/patterns?search=cache", &groups)
	if len(groups) != 1 || len(groups[0].Patterns) != 1 || groups[0].Patterns[0].Count != 2 {
		t.Fatalf("search=cache: %+v, want one pattern seen twice", groups)
	}

	getJSON(t, srv.handlePatterns, "/api/patterns?group_by=severity&namespace=shop", &groups)
	if len(groups) != 1 || groups[0].GroupValue != "ERROR" {
		t.Fatalf("shop by severity: %+v, want only ERROR", groups)
	}
}

func TestWords(t *testing.T) {
	srv := parityServer()
	var words []engine.WordCount
	getJSON(t, srv.handleWords, "/api/words?limit=2", &words)
	if len(words) != 2 || words[0].Count < words[1].Count {
		t.Fatalf("words = %+v, want 2 sorted by count", words)
	}
}

func TestStreamFiltersMatchExactly(t *testing.T) {
	eng := engine.NewEngine(100, nil, nil, false)
	for _, l := range []tui.LogEntry{
		{Severity: "INFO", Message: "charged card", Attributes: map[string]string{"service.name": "pay"}},
		{Severity: "INFO", Message: "calling payment backend", Attributes: map[string]string{"service.name": "cart"}},
		{Severity: "ERROR", Message: "pay down", Attributes: map[string]string{"k8s.namespace": "shop", "k8s.pod": "pay-1"}},
		{Severity: "WARN", Message: "pay slow", Attributes: map[string]string{"source_file": "/var/log/a,b.log"}},
	} {
		l.Timestamp = time.Unix(1700000000, 0)
		eng.Ingest(l)
	}
	srv := NewServer(eng, nil, "test", nil)

	for query, want := range map[string]string{
		"service=pay":                   "charged card",
		"stream=cart":                   "calling payment backend",
		"stream=shop/pay-1":             "pay down",
		"stream=%2Fvar%2Flog%2Fa,b.log": "pay slow",
	} {
		var logs []engine.LogSample
		getJSON(t, srv.handleLogs, "/api/logs?"+query, &logs)
		if len(logs) != 1 || logs[0].Message != want {
			t.Errorf("%s: logs = %+v, want only %q", query, logs, want)
		}
		var groups []engine.PatternGroup
		getJSON(t, srv.handlePatterns, "/api/patterns?"+query, &groups)
		if len(groups) != 1 || len(groups[0].Patterns) != 1 {
			t.Errorf("%s: patterns = %+v, want one", query, groups)
		}
	}
}

func TestSeverityHeatmap(t *testing.T) {
	srv := parityServer()
	var got engine.SeverityHeatmap
	getJSON(t, srv.handleSeverityHeatmap, "/api/severity-heatmap?group_by=namespace", &got)
	if len(got.GroupValues) != 2 || len(got.Buckets) != 4 {
		t.Fatalf("heatmap = %+v, want 2 namespaces and 4 buckets", got)
	}
	for _, b := range got.Buckets {
		want := map[string]string{"shop": "ERROR", "infra": "INFO"}[b.GroupValue]
		if len(b.Counts) != 1 || b.Counts[want] != 1 {
			t.Errorf("%s: counts = %v, want one %s", b.GroupValue, b.Counts, want)
		}
	}
}
