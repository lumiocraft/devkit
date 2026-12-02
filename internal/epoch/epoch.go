// Package epoch converts between Unix timestamps and dates.
package epoch

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Parse reads a Unix timestamp (seconds, milliseconds, microseconds or
// nanoseconds, guessed from the size) or a date in a few common layouts. Dates without a zone are read as UTC.
func Parse(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	if t, ok := parseFractional(s); ok {
		return t, nil
	}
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
	return time.Time{}, fmt.Errorf("cannot read %q as a timestamp or date (try 1700000000, 1700000000.5, 1700000000000 or 2023-11-14T22:13:20Z; dates without a zone are read as UTC)", s)
}

// parseFractional reads 1700000000.5 or 1700000000123.25: the whole part picks
// the unit (seconds, milliseconds, ...) and the fraction is kept to the nanosecond.
func parseFractional(s string) (time.Time, bool) {
	whole, frac, ok := strings.Cut(s, ".")
	if !ok || frac == "" {
		return time.Time{}, false
	}
	for _, c := range frac {
		if c < '0' || c > '9' {
			return time.Time{}, false
		}
	}
	n, err := strconv.ParseInt(whole, 10, 64)
	if err != nil {
		return time.Time{}, false
	}
	base, err := Parse(whole)
	if err != nil {
		return time.Time{}, false
	}
	a := n
	if a < 0 {
		a = -a
	}
	var unitNs int64
	switch {
	case a < 100_000_000_000:
		unitNs = 1_000_000_000
	case a < 100_000_000_000_000:
		unitNs = 1_000_000
	case a < 100_000_000_000_000_000:
		unitNs = 1_000
	default:
		unitNs = 1
	}
	if len(frac) > 9 {
		frac = frac[:9]
	}
	f, _ := strconv.ParseInt(frac+strings.Repeat("0", 9-len(frac)), 10, 64) // fraction in billionths
	add := time.Duration(f * unitNs / 1_000_000_000)
	if n < 0 || strings.HasPrefix(whole, "-") {
		add = -add
	}
	return base.Add(add), true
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
