package main

import (
	"slices"
	"testing"
	"time"

	"github.com/control-theory/gonzo/internal/analyzer"
	"github.com/control-theory/gonzo/internal/engine"
	"github.com/control-theory/gonzo/internal/memory"
	"github.com/control-theory/gonzo/internal/otlplog"
	"github.com/control-theory/gonzo/internal/tui"
)

func TestUnclosedJSONDoesNotHideLaterLines(t *testing.T) {
	for name, tc := range map[string]struct{ lines, want []string }{
		"JSON line cut short": {
			lines: []string{`{"level":"info","msg":"cut in the mid`, `{"level":"error","msg":"next"}`, `last`},
			want:  []string{`{"level":"info","msg":"cut in the mid`, `next`, `last`},
		},
		"cut where the next object could still be part of it": {
			lines: []string{`{"ids":[1,`, `{"msg":"next"}`, `{"msg":"last"}`},
			want:  []string{`{"ids":[1,`, `next`, `last`},
		},
		"text with an unclosed bracket": {
			lines: []string{`{app} starting [worker 1`, `next`, `last`},
			want:  []string{`{app} starting [worker 1`, `next`, `last`},
		},
		"line break inside a string": {
			lines: []string{`{"msg":"Traceback:`, `  File "app.py", line 1`, `KeyError: 1"}`, `last`},
			want:  []string{`{"msg":"Traceback:`, `  File "app.py", line 1`, `KeyError: 1"}`, `last`},
		},
		"unclosed at the end of the input": {
			lines: []string{`first`, `{"msg":"cut`, `  {"msg":"cut again`},
			want:  []string{`first`, `{"msg":"cut`, `  {"msg":"cut again`},
		},
		"object on several lines": {
			lines: []string{`{`, `  "msg": "one",`, `  "tags": [`, `    "a"`, `  ]`, `}`, `{"msg":"two"}`},
			want:  []string{`one`, `two`},
		},
		"object on several lines without indentation": {
			lines: []string{`{`, `"msg": "one",`, `"http": {`, `"status": 200`, `}`, `}`, `{"msg":"two"}`},
			want:  []string{`one`, `two`},
		},
		"indented object that is not JSON": {
			lines: []string{`{`, `  msg: 'one',`, `  tags: [ 'a' ]`, `}`, `two`},
			want:  []string{"{   msg: 'one',   tags: [ 'a' ] }", `two`},
		},
	} {
		t.Run(name, func(t *testing.T) {
			text := analyzer.NewTextAnalyzer()
			m := &simpleTuiModel{
				formatDetector: otlplog.NewFormatDetector(),
				logConverter:   otlplog.NewLogConverter(),
				textAnalyzer:   text,
				otlpAnalyzer:   analyzer.NewOTLPAnalyzer(),
				freqMemory:     memory.NewFrequencyMemory(100),
				dashboard:      tui.NewDashboardModel(100, time.Second, "", "", text.GetStopWords(), false, false),
				engine:         engine.NewEngine(100, text.GetStopWords(), nil, false),
				severityCounts: &tui.SeverityCounts{},
			}
			for _, line := range tc.lines {
				m.processLogLine(line)
			}
			m.Update(finishedMsg{})

			var got []string
			for _, entry := range m.engine.GetAllLogEntries() {
				got = append(got, entry.Message)
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("shown entries:\n got %q\nwant %q", got, tc.want)
			}
		})
	}
}
