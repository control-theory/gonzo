package formats

import (
	"encoding/json"
	"math"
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
		{"float32 seconds", float32(1765400000), time.Unix(int64(float32(1765400000)), 0)},
		{"int32 seconds", int32(1765400000), want},
		{"uint64 nanoseconds", uint64(1765400000000000001), want.Add(time.Nanosecond)},
		{"json.Number seconds", json.Number("1765400000"), want},
		{"json.Number fractional seconds", json.Number("1765400000.25"), want.Add(250 * time.Millisecond)},
		{"zero epoch", float64(0), time.Unix(0, 0)},
		{"negative epoch", -1.5, time.Unix(-1, -500000000)},
		// Pin the unit cut-offs: the last value of a bucket and the first of the next.
		{"last seconds value", float64(9999999999), time.Unix(9999999999, 0)},
		{"first milliseconds value", float64(1e10), time.Unix(1e7, 0)},
		{"first microseconds value", float64(1e13), time.Unix(1e7, 0)},
		{"first nanoseconds value", float64(1e16), time.Unix(1e7, 0)},
		// Above ~9.22e9 seconds, scaling to nanoseconds would overflow int64.
		{"large seconds value", float64(9.5e9), time.Unix(9500000000, 0)},
		{"large milliseconds value", float64(9.5e12), time.Unix(9500000000, 0)},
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

func TestParseTimestampAutoRejectsNonFiniteAndHex(t *testing.T) {
	p := &Parser{}
	values := []any{"NaN", "nan", "Inf", "+Inf", "-Inf", "Infinity", "0x1p30", math.NaN(), math.Inf(1), math.Inf(-1)}
	for _, format := range []string{"auto", ""} {
		for _, v := range values {
			if got, err := p.ParseTimestamp(v, format); err == nil {
				t.Errorf("ParseTimestamp(%v, %q) = %v, want an error", v, format, got)
			}
		}
	}
}
