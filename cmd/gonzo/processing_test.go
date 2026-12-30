package main

import (
	"slices"
	"testing"
	"time"

	"github.com/control-theory/gonzo/internal/analyzer"
	"github.com/control-theory/gonzo/internal/engine"
	"github.com/control-theory/gonzo/internal/formats"
	"github.com/control-theory/gonzo/internal/memory"
	"github.com/control-theory/gonzo/internal/otlplog"
	"github.com/control-theory/gonzo/internal/tui"
)

// Every entry of a Loki batch must be shown, on one line or pretty-printed.
func TestBatchFormatShowsEveryEntry(t *testing.T) {
	format, err := formats.LoadFormat("../../formats/loki-batch.yaml")
	if err != nil {
		t.Fatal(err)
	}
	parser, err := formats.NewParser(format)
	if err != nil {
		t.Fatal(err)
	}

	for name, lines := range map[string][]string{
		"one line": {
			`{"streams":[{"stream":{"service_name":"api"},"values":[["1757868645952371585","one"],["1757868645952371586","two"]]},{"stream":{"service_name":"db"},"values":[["1757868645952371587","three"]]}]}`,
		},
		"several lines": {
			`{"streams": [`,
			`  {"stream": {"service_name": "api"}, "values": [["1757868645952371585", "one"], ["1757868645952371586", "two"]]},`,
			`  {"stream": {"service_name": "db"}, "values": [["1757868645952371587", "three"]]}`,
			`]}`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			text := analyzer.NewTextAnalyzer()
			m := &simpleTuiModel{
				formatDetector: otlplog.NewFormatDetectorWithFormat(format.Name),
				logConverter:   otlplog.NewLogConverterWithFormat(format.Name, parser),
				customParser:   parser,
				textAnalyzer:   text,
				otlpAnalyzer:   analyzer.NewOTLPAnalyzer(),
				freqMemory:     memory.NewFrequencyMemory(100),
				dashboard:      tui.NewDashboardModel(100, time.Second, "", "", text.GetStopWords(), false, false),
				engine:         engine.NewEngine(100, text.GetStopWords(), nil, false),
				severityCounts: &tui.SeverityCounts{},
			}
			for _, line := range lines {
				m.processLogLine(line)
			}

			var got []string
			for _, entry := range m.engine.GetAllLogEntries() {
				got = append(got, entry.Attributes["service"]+" "+entry.Message)
			}
			if want := []string{"api one", "api two", "db three"}; !slices.Equal(got, want) {
				t.Errorf("shown entries = %q, want %q", got, want)
			}
		})
	}
}
