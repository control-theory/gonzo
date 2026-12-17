package formats

import (
	"encoding/json"
	"testing"
)

func TestExpandBatchNestedArrays(t *testing.T) {
	format := &Format{
		Name: "loki-batch",
		Type: "json",
		Batch: BatchConfig{
			Enabled:    true,
			ExpandPath: "streams[].values[]",
		},
		Mapping: FieldMapping{
			Body: FieldExtractor{Field: "streams[0].values[0][1]"},
		},
	}
	p, err := NewParser(format)
	if err != nil {
		t.Fatalf("NewParser error: %v", err)
	}

	batch := `{"streams":[{"stream":{"app":"web"},"values":[["1000","first"],["2000","second"]]}]}`
	expanded, err := p.ExpandBatch(batch)
	if err != nil {
		t.Fatalf("ExpandBatch error: %v", err)
	}
	if len(expanded) != 2 {
		t.Fatalf("ExpandBatch returned %d items, want 2: %v", len(expanded), expanded)
	}

	wantBodies := []string{"first", "second"}
	for i, line := range expanded {
		var obj map[string]any
		if err := json.Unmarshal([]byte(line), &obj); err != nil {
			t.Fatalf("expanded[%d] invalid JSON: %v", i, err)
		}
		streams, ok := obj["streams"].([]any)
		if !ok || len(streams) != 1 {
			t.Fatalf("expanded[%d] streams = %#v, want 1 stream", i, obj["streams"])
		}
		stream0, ok := streams[0].(map[string]any)
		if !ok {
			t.Fatalf("expanded[%d] streams[0] not object: %#v", i, streams[0])
		}
		vals, ok := stream0["values"].([]any)
		if !ok || len(vals) != 1 {
			t.Fatalf("expanded[%d] streams[0].values = %#v, want 1 value", i, stream0["values"])
		}
		parsed, err := p.ParseLogLine(line)
		if err != nil {
			t.Fatalf("ParseLogLine(%d) error: %v", i, err)
		}
		if got := p.ExtractField(parsed, format.Mapping.Body, "body"); got != wantBodies[i] {
			t.Fatalf("expanded[%d] body = %q, want %q", i, got, wantBodies[i])
		}
	}
}
