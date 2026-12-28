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
		{"unpadded date", "1/2 15:04:05", "1/1 09:00:00", now, at(2027, time.January, 1, 9, 0)},
		{"weekday only", "Mon 15:04:05", "Thu 00:04:00", now, at(2027, time.January, 1, 0, 4)},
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

func TestCompleteDateInIANAZone(t *testing.T) {
	tests := []struct {
		zone, layout, value, want string
	}{
		{"America/New_York", "Jan _2 15:04:05 MST", "Jul 14 10:15:00 EDT", "2026-07-14T14:15:00Z"},
		{"America/New_York", "Jan _2 15:04:05 MST", "Dec 24 10:15:00 EST", "2025-12-24T15:15:00Z"},
		{"America/New_York", "15:04:05 MST", "10:15:00 EDT", "2026-07-15T14:15:00Z"},
		{"America/New_York", "002 15:04:05", "060 10:15:00", "2026-03-01T15:15:00Z"},
		{"America/New_York", "002 15:04:05", "366 10:15:00", "2024-12-31T15:15:00Z"},
		// Havana skips midnight on this day.
		{"America/Havana", "Jan _2 15:04:05", "Mar  8 01:30:00", "2026-03-08T05:30:00Z"},
		{"America/Havana", "Jan _2 15:04:05", "Mar  8 00:30:00", "2026-03-08T04:30:00Z"},
	}

	for _, tt := range tests {
		loc, err := time.LoadLocation(tt.zone)
		if err != nil {
			t.Fatal(err)
		}
		got, err := completeDate(tt.layout, tt.value, time.Date(2026, time.July, 15, 12, 0, 0, 0, loc))
		if err != nil {
			t.Fatal(err)
		}
		if s := got.UTC().Format(time.RFC3339); s != tt.want {
			t.Errorf("%s: completeDate(%q) = %s, want %s", tt.zone, tt.value, s, tt.want)
		}
	}
}

func TestParseNamedZoneAtNewYear(t *testing.T) {
	local := time.Local
	defer func() { time.Local = local }()

	for _, tt := range []struct{ zone, value string }{
		{"America/New_York", "Dec 31 23:59:00 EST"},
		{"Europe/Berlin", "Jan  1 00:00:00 CET"},
	} {
		loc, err := time.LoadLocation(tt.zone)
		if err != nil {
			t.Fatal(err)
		}
		time.Local = loc
		got, err := Parse("Jan _2 15:04:05 MST", tt.value)
		if err != nil {
			t.Fatal(err)
		}
		if s := got.Format("Jan _2 15:04:05 MST"); s != tt.value || got.Year() < 2000 {
			t.Errorf("Parse(%q) = %v", tt.value, got)
		}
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
