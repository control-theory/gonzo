package timestamp

import (
	"testing"
	"time"
)

func TestCompleteDate(t *testing.T) {
	zone := time.FixedZone("UTC+6", 6*60*60)
	at := func(year int, month time.Month, day, hour, min int) time.Time {
		return time.Date(year, month, day, hour, min, 0, 0, zone)
	}
	now := at(2027, time.January, 1, 0, 5)

	tests := []struct {
		name          string
		layout, value string
		now, want     time.Time
	}{
		{"syslog", "Jan _2 15:04:05", "Jan  1 00:04:00", now, at(2027, time.January, 1, 0, 4)},
		{"December read in January", "Jan _2 15:04:05", "Dec 31 23:59:00", now, at(2026, time.December, 31, 23, 59)},
		{"January read in December", "Jan _2 15:04:05", "Jan  1 00:01:00", at(2026, time.December, 31, 23, 59), at(2027, time.January, 1, 0, 1)},
		{"sender clock ahead", "Jan 02 15:04:05", "Jan 01 09:00:00", now, at(2027, time.January, 1, 9, 0)},
		{"more than a day ahead", "Jan 02 15:04:05", "Jan 03 09:00:00", now, at(2026, time.January, 3, 9, 0)},
		{"leap day", "Jan _2 15:04:05", "Feb 29 12:00:00", now, at(2024, time.February, 29, 12, 0)},
		{"numeric date", "01/02 15:04", "01/01 00:04", now, at(2027, time.January, 1, 0, 4)},
		{"time only", "15:04:05", "00:04:00", now, at(2027, time.January, 1, 0, 4)},
		{"time only before midnight", "15:04:05", "23:59:00", now, at(2026, time.December, 31, 23, 59)},
		{"time only just after midnight", "15:04:05", "00:01:00", at(2026, time.December, 31, 23, 59), at(2027, time.January, 1, 0, 1)},
		{"written zone", "Jan _2 15:04:05 -07:00", "Dec 31 17:00:00 +00:00", now, at(2026, time.December, 31, 23, 0)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := completeDate(tt.layout, tt.value, tt.now)
			if err != nil {
				t.Fatal(err)
			}
			if !got.Equal(tt.want) {
				t.Errorf("completeDate(%q) = %v, want %v", tt.value, got, tt.want)
			}
		})
	}
}

func TestParseFromTextWithoutYear(t *testing.T) {
	p := NewParser()

	for _, line := range []string{"Dec 24 10:15:00 web1 sshd[99]: ERROR login failed", "10:15:00 INFO started"} {
		got := p.ParseFromText(line)
		if !got.Found {
			t.Fatalf("%q: no timestamp", line)
		}
		if age := time.Since(got.Timestamp); age < -24*time.Hour || age > 367*24*time.Hour {
			t.Errorf("%q: got %v", line, got.Timestamp)
		}
		if h, m, _ := got.Timestamp.Clock(); h != 10 || m != 15 || got.Timestamp.Location() != time.Local {
			t.Errorf("%q: want 10:15 local, got %v", line, got.Timestamp)
		}
	}
}
