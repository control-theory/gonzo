package timestamp

import (
	"fmt"
	"strings"
	"time"
)

// Parse is time.Parse for log timestamps. A syslog or time-only timestamp has no
// year, which time.Parse reads as year 0, so such a timestamp is taken to be in
// local time and given the date of its most recent occurrence.
func Parse(layout, value string) (time.Time, error) {
	t, err := time.Parse(layout, value)
	// A named zone on local mean time can move year 0 into year -1 or 1.
	if err != nil || t.Year() > 1 || strings.Contains(layout, "2006") {
		return t, err
	}
	return completeDate(layout, value, time.Now())
}

func completeDate(layout, value string, now time.Time) (time.Time, error) {
	// A zone written in the value still wins over now's. In year 0 a named zone
	// is on local mean time, so t's clock can be off: each candidate date is put
	// in front of the value and parsed again.
	t, err := time.ParseInLocation(layout, value, now.Location())
	if err != nil {
		return t, err
	}

	// The layout has a date if two Mondays format differently with it. This
	// covers every month, day and day-of-year element, but not a weekday alone.
	dated := time.Date(2001, time.January, 1, 0, 0, 0, 0, time.UTC).Format(layout) !=
		time.Date(2001, time.February, 5, 0, 0, 0, 0, time.UTC).Format(layout)

	if !dated {
		// Today, unless that is ahead of the clock: then it was before midnight.
		year, month, day := now.In(t.Location()).Date()
		latest := now.Add(time.Hour)
		for offset := 1; ; offset-- {
			date := time.Date(year, month, day+offset, 0, 0, 0, 0, time.UTC).Format("2006-01-02 ")
			c, err := time.ParseInLocation("2006-01-02 "+layout, date+value, now.Location())
			if err != nil || !c.After(latest) {
				return c, err
			}
		}
	}

	// A day of leeway for clock skew. A December line read in January belongs to
	// last year. February 29 and day 366 only parse in a leap year, the last of
	// which is at most 8 years back.
	latest := now.Add(24 * time.Hour)
	for year := now.Year() + 1; ; year-- {
		c, err := time.ParseInLocation("2006 "+layout, fmt.Sprintf("%04d ", year)+value, now.Location())
		if (err == nil && !c.After(latest)) || year < now.Year()-8 {
			return c, err
		}
	}
}
