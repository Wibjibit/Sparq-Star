// Package common hosts stateless helpers shared by every daemon log watcher.
// The G4KLX daemons all rotate their logs on UTC midnight using the same
// filename pattern -> <Daemon>-YYYY-MM-DD.log. A call that starts at 23:59:59
// UTC can land its terminator line in the previous day's file moments after
// the new file has been created, so the upstream PHP dashboard always peeked
// at yesterday's log for the first 60 s of the day (`86340 = 86400 - 60`).
// See Plans/research-notes/live-data-sources.md for the full rationale.
package common

import (
	"fmt"
	"time"
)

// DefaultLookback is the 60 s window copied from the legacy WPSD helper. The
// original constant is written as `time() - 86340` in PHP, i.e. 86400 - 60.
const DefaultLookback = 60 * time.Second

// FilenameForDay formats a Go reference-time pattern (e.g. "MMDVM-2006-01-02.log")
// against the UTC date of `day`. Callers pass any `time.Time`; only the UTC
// date portion is used, which keeps the helper safe against local-time drift.
func FilenameForDay(pattern string, day time.Time) string {
	return day.UTC().Format(pattern)
}

// UTCDay returns the UTC midnight boundary containing `t`.
func UTCDay(t time.Time) time.Time {
	u := t.UTC()
	return time.Date(u.Year(), u.Month(), u.Day(), 0, 0, 0, 0, time.UTC)
}

// CurrentAndLookback reports the filenames a watcher should care about at
// `now`, given a daemon-specific filename `pattern` and a `lookback` window
// (use DefaultLookback for the WPSD-compatible 60 s behaviour).
//
// today is always the UTC-today filename. yesterday is the UTC-yesterday
// filename. yesterdayActive is true when `now` is still within `lookback` of
// the most recent UTC midnight; watchers should keep tailing the old file
// while the flag is true and drop it once it flips to false.
//
// A zero or negative `lookback` disables the look-back entirely.
func CurrentAndLookback(now time.Time, pattern string, lookback time.Duration) (today, yesterday string, yesterdayActive bool) {
	if pattern == "" {
		return "", "", false
	}

	u := now.UTC()
	today = FilenameForDay(pattern, u)
	yesterday = FilenameForDay(pattern, u.AddDate(0, 0, -1))

	if lookback <= 0 {
		return today, yesterday, false
	}

	midnight := UTCDay(u)
	yesterdayActive = u.Sub(midnight) < lookback
	return today, yesterday, yesterdayActive
}

// NextMidnight returns the next UTC midnight strictly after `now`. Watchers
// use it to schedule a timer that forces a filename check even if no fsnotify
// CREATE event fires (e.g. daemons that pre-create the next-day file).
func NextMidnight(now time.Time) time.Time {
	return UTCDay(now).Add(24 * time.Hour)
}

// LookbackExpiry returns the instant at which `yesterdayActive` will become
// false for the UTC day containing `now`. If `now` is already past the
// window, the returned time is in the past.
func LookbackExpiry(now time.Time, lookback time.Duration) time.Time {
	if lookback <= 0 {
		return UTCDay(now)
	}
	return UTCDay(now).Add(lookback)
}

// FormatDayOnly extracts just the UTC date portion of `t` as YYYY-MM-DD. It
// is provided so callers emitting LineEvent.FileDay values stay consistent
// with the filename-building helper above.
func FormatDayOnly(t time.Time) string {
	return t.UTC().Format("2006-01-02")
}

// ValidatePattern returns a non-nil error if `pattern` does not contain any
// reference-time day tokens. This catches the common mistake of passing a
// literal filename instead of a Go time pattern.
func ValidatePattern(pattern string) error {
	sample := time.Date(2006, 1, 2, 0, 0, 0, 0, time.UTC).Format(pattern)
	other := time.Date(2007, 3, 4, 0, 0, 0, 0, time.UTC).Format(pattern)
	if sample == other {
		return fmt.Errorf("common: pattern %q has no date tokens", pattern)
	}
	return nil
}
