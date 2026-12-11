package timestamp

import (
	"testing"
	"time"
)

func TestParseTimestampUnixScales(t *testing.T) {
	p := NewParser()
	want := time.Date(2025, 12, 10, 20, 53, 20, 0, time.UTC)

	tests := []struct {
		name  string
		value any
		want  time.Time
	}{
		{"seconds float", float64(1765400000), want},
		{"seconds with fraction", 1765400000.25, want.Add(250 * time.Millisecond)},
		{"seconds int64", int64(1765400000), want},
		{"seconds int", 1765400000, want},
		{"seconds string", "1765400000", want},
		{"milliseconds", float64(1765400000123), want.Add(123 * time.Millisecond)},
		{"microseconds", float64(1765400000123456), want.Add(123456 * time.Microsecond)},
		{"nanoseconds", int64(1765400000000000000), want},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := p.ParseTimestamp(tt.value)
			if !ok {
				t.Fatalf("ParseTimestamp(%v) not parsed", tt.value)
			}
			// Float64 cannot hold every nanosecond digit; a microsecond is plenty.
			if d := got.Sub(tt.want); d < -time.Microsecond || d > time.Microsecond {
				t.Errorf("ParseTimestamp(%v) = %v, want %v", tt.value, got.UTC(), tt.want)
			}
		})
	}
}
