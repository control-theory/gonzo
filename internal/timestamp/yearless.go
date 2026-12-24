package timestamp

import (
	"strings"
	"time"
)

// Parse is time.Parse for log timestamps. A syslog or time-only timestamp has no
// year, which time.Parse reads as year 0, so such a timestamp is taken to be in
// local time and given the date of its most recent occurrence.
func Parse(layout, value string) (time.Time, error) {
	t, err := time.Parse(layout, value)
	if err != nil || t.Year() != 0 {
		return t, err
	}
	return completeDate(layout, value, time.Now())
}

func completeDate(layout, value string, now time.Time) (time.Time, error) {
	// A zone written in the value still wins over now's.
	t, err := time.ParseInLocation(layout, value, now.Location())
	if err != nil {
		return t, err
	}
	on := func(year int, month time.Month, day int) time.Time {
		return time.Date(year, month, day, t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), t.Location())
	}

	// Without a date in the layout, time.Parse reports January 1.
	dated := t.YearDay() > 1
	for _, token := range []string{"Jan", "01", "02", "_2"} {
		dated = dated || strings.Contains(layout, token)
	}

	if !dated {
		// Today, unless that is ahead of the clock: then it was before midnight.
		year, month, day := now.In(t.Location()).Date()
		latest := now.Add(time.Hour)
		for offset := 1; ; offset-- {
			if c := on(year, month, day+offset); !c.After(latest) {
				return c, nil
			}
		}
	}

	// A day of leeway for clock skew. A December line read in January belongs to
	// last year, and February 29 to the last leap year.
	latest := now.Add(24 * time.Hour)
	for year := now.Year() + 1; ; year-- {
		if c := on(year, t.Month(), t.Day()); c.Day() == t.Day() && !c.After(latest) {
			return c, nil
		}
	}
}
