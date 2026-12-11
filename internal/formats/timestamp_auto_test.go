package formats

import (
	"testing"
	"time"
)

func TestParseTimestampAutoNumericEpochs(t *testing.T) {
	p := &Parser{}
	want := time.Date(2025, 12, 10, 20, 53, 20, 0, time.UTC)

	tests := []struct {
		name  string
		value any
		want  time.Time
	}{
		// encoding/json decodes every JSON number as float64.
		{"json seconds", float64(1765400000), want},
		{"json fractional seconds", 1765400000.25, want.Add(250 * time.Millisecond)},
		{"json milliseconds", float64(1765400000123), want.Add(123 * time.Millisecond)},
		{"json microseconds", float64(1765400000123456), want.Add(123456 * time.Microsecond)},
		{"int64 seconds", int64(1765400000), want},
		{"int milliseconds", 1765400000123, want.Add(123 * time.Millisecond)},
		{"string seconds", "1765400000", want},
		{"string fractional seconds", "1765400000.25", want.Add(250 * time.Millisecond)},
		{"string microseconds", "1765400000123456", want.Add(123456 * time.Microsecond)},
		{"string nanoseconds", "1765400000000000001", want.Add(time.Nanosecond)},
		{"rfc3339 string", "2025-12-10T20:53:20Z", want},
	}

	for _, format := range []string{"auto", ""} {
		for _, tt := range tests {
			t.Run(format+"/"+tt.name, func(t *testing.T) {
				got, err := p.ParseTimestamp(tt.value, format)
				if err != nil {
					t.Fatalf("ParseTimestamp(%v, %q) error: %v", tt.value, format, err)
				}
				// float64 cannot hold every nanosecond digit; a microsecond is plenty.
				if d := got.Sub(tt.want); d < -time.Microsecond || d > time.Microsecond {
					t.Errorf("ParseTimestamp(%v, %q) = %v, want %v", tt.value, format, got.UTC(), tt.want)
				}
			})
		}
	}
}
