package formats

import (
	"testing"
	"time"
)

func TestParseJSONPathUnclosedBracket(t *testing.T) {
	done := make(chan []string, 1)
	go func() {
		done <- parseJSONPath("items[0")
	}()

	select {
	case parts := <-done:
		if len(parts) != 2 || parts[0] != "items" || parts[1] != "[0" {
			t.Fatalf("parseJSONPath(\"items[0\") = %q, want [\"items\" \"[0\"]", parts)
		}
	case <-time.After(200 * time.Millisecond):
		t.Fatal("parseJSONPath hung on unclosed '['")
	}

	got := extractJSONField(map[string]any{"items": []any{"a"}}, "items[0")
	if got != nil {
		t.Fatalf("extractJSONField on unclosed bracket = %v, want nil", got)
	}
}
