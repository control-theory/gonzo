package formats

import (
	"testing"
	"time"
)

func TestParseTimestampWithoutYear(t *testing.T) {
	p := &Parser{}

	for _, format := range []string{"auto", "Jan _2 15:04:05", "15:04:05"} {
		value := "Dec 24 10:15:00"
		if format == "15:04:05" {
			value = "10:15:00"
		}
		got, err := p.ParseTimestamp(value, format)
		if err != nil {
			t.Fatalf("%s: %v", format, err)
		}
		if age := time.Since(got); age < -24*time.Hour || age > 367*24*time.Hour {
			t.Errorf("%s: got %v", format, got)
		}
		if h, m, _ := got.Clock(); h != 10 || m != 15 || got.Location() != time.Local {
			t.Errorf("%s: want 10:15 local, got %v", format, got)
		}
	}
}
