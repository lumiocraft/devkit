// Package epoch converts between Unix timestamps and dates.
package epoch

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Parse reads a Unix timestamp (seconds, milliseconds, microseconds or
// nanoseconds, guessed from the size) or a date in a few common layouts.
func Parse(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	if n, err := strconv.ParseInt(s, 10, 64); err == nil {
		a := n
		if a < 0 {
			a = -a
		}
		switch {
		case a < 100_000_000_000: // up to year 5138 in seconds
			return time.Unix(n, 0).UTC(), nil
		case a < 100_000_000_000_000:
			return time.UnixMilli(n).UTC(), nil
		case a < 100_000_000_000_000_000:
			return time.UnixMicro(n).UTC(), nil
		default:
			return time.Unix(0, n).UTC(), nil
		}
	}
	for _, layout := range []string{time.RFC3339Nano, "2006-01-02T15:04:05", "2006-01-02 15:04:05", "2006-01-02 15:04", "2006-01-02"} {
		if t, err := time.Parse(layout, s); err == nil {
			return t.UTC(), nil
		}
	}
	return time.Time{}, fmt.Errorf("cannot read %q as a timestamp or date (try 1700000000, 1700000000000 or 2023-11-14T22:13:20Z)", s)
}

// Describe lists the time in the usual forms.
func Describe(t time.Time, loc *time.Location) []string {
	return []string{
		"seconds       " + strconv.FormatInt(t.Unix(), 10),
		"milliseconds  " + strconv.FormatInt(t.UnixMilli(), 10),
		"UTC           " + t.UTC().Format(time.RFC3339),
		"local         " + t.In(loc).Format("2006-01-02 15:04:05 MST (-07:00)"),
	}
}
