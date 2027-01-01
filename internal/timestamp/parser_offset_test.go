package timestamp

import (
	"testing"
	"time"
)

func TestParseFromTextNumericOffsets(t *testing.T) {
	p := NewParser()
	want := time.Date(2025, 12, 10, 16, 3, 20, 0, time.UTC)

	tests := []struct {
		line string
		want time.Time
	}{
		{"2025-12-10T16:03:20.1Z INFO started", want.Add(100 * time.Millisecond)},
		{"2025-12-10T21:33:20.25+05:30 INFO started", want.Add(250 * time.Millisecond)},
		{"2025-12-10 08:03:20,25-0800 INFO started", want.Add(250 * time.Millisecond)},
		{"[2025-12-10 16:03:20.1] INFO started", want.Add(100 * time.Millisecond)},
		{"[2025-12-10 16:03:20.123456789] INFO started", want.Add(123456789 * time.Nanosecond)},
		{"2025-12-10T21:33:20+0530 INFO started", want},
		{"2025-12-10T21:33:20.250+0530 INFO started", want.Add(250 * time.Millisecond)},
		{"2025-12-10T08:03:20-0800 INFO started", want},
		{"2025-12-10 21:33:20+05:30 INFO started", want},
		{"2025-12-10 21:33:20.123456+05:30 INFO started", want.Add(123456 * time.Microsecond)},
		{"2025-12-10 08:03:20-0800 INFO started", want},
		{"2025-12-10 16:03:20Z INFO started", want},
		// Formats that already worked keep working.
		{"2025-12-10T21:33:20+05:30 INFO started", want},
		{"2025-12-10T16:03:20Z INFO started", want},
	}

	for _, tt := range tests {
		t.Run(tt.line, func(t *testing.T) {
			got := p.ParseFromText(tt.line)
			if !got.Found {
				t.Fatalf("ParseFromText(%q) found no timestamp", tt.line)
			}
			if !got.Timestamp.Equal(tt.want) {
				t.Errorf("ParseFromText(%q) = %v, want %v", tt.line, got.Timestamp.UTC(), tt.want)
			}
			if got.Remaining != "INFO started" {
				t.Errorf("ParseFromText(%q).Remaining = %q, want %q", tt.line, got.Remaining, "INFO started")
			}
		})
	}
}
