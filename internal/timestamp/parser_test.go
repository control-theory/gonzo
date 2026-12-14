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
		// Pin the unit cut-offs: the last value of a bucket and the first of the next.
		{"last seconds value", float64(1e11), time.Unix(1e11, 0)},
		{"first milliseconds value", float64(1e11 + 1), time.Unix(1e8, 1e6)},
		{"last milliseconds value", float64(1e14), time.Unix(1e11, 0)},
		{"first microseconds value", float64(1e14 + 1), time.Unix(1e8, 1e3)},
		{"last microseconds value", float64(1e17), time.Unix(1e11, 0)},
		{"first nanoseconds value", float64(1e17 + 64), time.Unix(1e8, 64)},
		// Scaling seconds to int64 nanoseconds overflows above ~9.22e9.
		{"large seconds value", float64(1e10), time.Unix(1e10, 0)},
		{"large seconds with fraction", 9.5e9 + 0.5, time.Unix(9500000000, 500000000)},
		{"large milliseconds value", float64(9.5e13), time.Unix(9.5e10, 0)},
		// Any numeric string is read as a Unix time, so a date-like number is seconds.
		{"numeric date-like string", "20240101", time.Unix(20240101, 0)},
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
