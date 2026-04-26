package common

import (
	"strings"
	"testing"
	"time"
)

const mmdvmPattern = "MMDVM-2006-01-02.log"

func mustTime(t *testing.T, s string) time.Time {
	t.Helper()
	ts, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		t.Fatalf("parse %q: %v", s, err)
	}
	return ts
}

func TestCurrentAndLookbackEdges(t *testing.T) {
	cases := []struct {
		name             string
		now              string
		pattern          string
		lookback         time.Duration
		wantToday        string
		wantYesterday    string
		wantActive       bool
	}{
		{
			name:          "one-second-before-midnight",
			now:           "2026-04-17T23:59:59Z",
			pattern:       mmdvmPattern,
			lookback:      DefaultLookback,
			wantToday:     "MMDVM-2026-04-17.log",
			wantYesterday: "MMDVM-2026-04-16.log",
			wantActive:    false,
		},
		{
			name:          "exactly-midnight",
			now:           "2026-04-18T00:00:00Z",
			pattern:       mmdvmPattern,
			lookback:      DefaultLookback,
			wantToday:     "MMDVM-2026-04-18.log",
			wantYesterday: "MMDVM-2026-04-17.log",
			wantActive:    true,
		},
		{
			name:          "within-lookback",
			now:           "2026-04-18T00:00:59Z",
			pattern:       mmdvmPattern,
			lookback:      DefaultLookback,
			wantToday:     "MMDVM-2026-04-18.log",
			wantYesterday: "MMDVM-2026-04-17.log",
			wantActive:    true,
		},
		{
			name:          "lookback-expired",
			now:           "2026-04-18T00:01:00Z",
			pattern:       mmdvmPattern,
			lookback:      DefaultLookback,
			wantToday:     "MMDVM-2026-04-18.log",
			wantYesterday: "MMDVM-2026-04-17.log",
			wantActive:    false,
		},
		{
			name:          "midday-no-lookback",
			now:           "2026-04-18T12:30:00Z",
			pattern:       mmdvmPattern,
			lookback:      DefaultLookback,
			wantToday:     "MMDVM-2026-04-18.log",
			wantYesterday: "MMDVM-2026-04-17.log",
			wantActive:    false,
		},
		{
			name:          "lookback-disabled",
			now:           "2026-04-18T00:00:30Z",
			pattern:       mmdvmPattern,
			lookback:      0,
			wantToday:     "MMDVM-2026-04-18.log",
			wantYesterday: "MMDVM-2026-04-17.log",
			wantActive:    false,
		},
		{
			name:          "local-time-coerced-to-utc",
			now:           "2026-04-18T00:00:30+02:00",
			pattern:       mmdvmPattern,
			lookback:      DefaultLookback,
			wantToday:     "MMDVM-2026-04-17.log",
			wantYesterday: "MMDVM-2026-04-16.log",
			wantActive:    false,
		},
		{
			name:          "year-boundary",
			now:           "2027-01-01T00:00:30Z",
			pattern:       mmdvmPattern,
			lookback:      DefaultLookback,
			wantToday:     "MMDVM-2027-01-01.log",
			wantYesterday: "MMDVM-2026-12-31.log",
			wantActive:    true,
		},
		{
			name:          "leap-day-boundary",
			now:           "2028-03-01T00:00:05Z",
			pattern:       mmdvmPattern,
			lookback:      DefaultLookback,
			wantToday:     "MMDVM-2028-03-01.log",
			wantYesterday: "MMDVM-2028-02-29.log",
			wantActive:    true,
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			now := mustTime(t, tc.now)
			today, yest, active := CurrentAndLookback(now, tc.pattern, tc.lookback)
			if today != tc.wantToday {
				t.Errorf("today: got %q want %q", today, tc.wantToday)
			}
			if yest != tc.wantYesterday {
				t.Errorf("yesterday: got %q want %q", yest, tc.wantYesterday)
			}
			if active != tc.wantActive {
				t.Errorf("yesterdayActive: got %v want %v", active, tc.wantActive)
			}
		})
	}
}

func TestCurrentAndLookbackEmptyPattern(t *testing.T) {
	today, yest, active := CurrentAndLookback(time.Now(), "", DefaultLookback)
	if today != "" || yest != "" || active {
		t.Errorf("empty pattern must return zeros, got (%q, %q, %v)", today, yest, active)
	}
}

func TestNextMidnight(t *testing.T) {
	now := mustTime(t, "2026-04-18T12:34:56Z")
	got := NextMidnight(now)
	want := mustTime(t, "2026-04-19T00:00:00Z")
	if !got.Equal(want) {
		t.Errorf("got %s want %s", got, want)
	}
}

func TestNextMidnightFromLocalTime(t *testing.T) {
	// 2026-04-18T23:30 in UTC+2 is 2026-04-18T21:30 UTC; next UTC midnight is 2026-04-19T00:00 UTC.
	loc := time.FixedZone("test", 2*60*60)
	now := time.Date(2026, 4, 18, 23, 30, 0, 0, loc)
	got := NextMidnight(now)
	want := mustTime(t, "2026-04-19T00:00:00Z")
	if !got.Equal(want) {
		t.Errorf("got %s want %s", got, want)
	}
}

func TestLookbackExpiry(t *testing.T) {
	now := mustTime(t, "2026-04-18T00:00:30Z")
	got := LookbackExpiry(now, DefaultLookback)
	want := mustTime(t, "2026-04-18T00:01:00Z")
	if !got.Equal(want) {
		t.Errorf("got %s want %s", got, want)
	}
}

func TestLookbackExpiryDisabled(t *testing.T) {
	now := mustTime(t, "2026-04-18T12:00:00Z")
	got := LookbackExpiry(now, 0)
	want := mustTime(t, "2026-04-18T00:00:00Z")
	if !got.Equal(want) {
		t.Errorf("got %s want %s", got, want)
	}
}

func TestValidatePattern(t *testing.T) {
	if err := ValidatePattern(mmdvmPattern); err != nil {
		t.Errorf("valid pattern rejected: %v", err)
	}
	if err := ValidatePattern("MMDVM-static.log"); err == nil {
		t.Error("expected error for pattern without date tokens")
	} else if !strings.Contains(err.Error(), "no date tokens") {
		t.Errorf("unexpected error text: %v", err)
	}
}

func TestFormatDayOnly(t *testing.T) {
	now := mustTime(t, "2026-04-18T23:59:59Z")
	if got := FormatDayOnly(now); got != "2026-04-18" {
		t.Errorf("got %q want 2026-04-18", got)
	}
}

func TestUTCDayNormalizesTimezone(t *testing.T) {
	// 2026-04-18T01:30 in UTC-5 is 2026-04-18T06:30 UTC; UTCDay should be
	// 2026-04-18 UTC, not 2026-04-17.
	loc := time.FixedZone("neg", -5*60*60)
	now := time.Date(2026, 4, 18, 1, 30, 0, 0, loc)
	got := UTCDay(now)
	want := mustTime(t, "2026-04-18T00:00:00Z")
	if !got.Equal(want) {
		t.Errorf("got %s want %s", got, want)
	}
}
