package clickup

import (
	"testing"
	"time"
)

func TestParseTimestamp(t *testing.T) {
	cases := []struct {
		name, in string
		ok       bool
		want     time.Time
	}{
		{"epoch milliseconds", "1767139200000", true, time.Date(2025, 12, 31, 0, 0, 0, 0, time.UTC)},
		{"epoch with spaces", " 1767139200000 ", true, time.Date(2025, 12, 31, 0, 0, 0, 0, time.UTC)},
		{"ISO date", "2026-01-10", true, time.Date(2026, 1, 10, 0, 0, 0, 0, time.UTC)},
		{"ISO date and time", "2026-01-02 09:30", true, time.Date(2026, 1, 2, 9, 30, 0, 0, time.UTC)},
		{"RFC3339 with offset", "2026-01-02T10:30:00+01:00", true, time.Date(2026, 1, 2, 9, 30, 0, 0, time.UTC)},
		{"English month", "Jan 5, 2026 3:00 PM", true, time.Date(2026, 1, 5, 15, 0, 0, 0, time.UTC)},
		{"English month day first", "5 Jan 2026 15:00", true, time.Date(2026, 1, 5, 15, 0, 0, 0, time.UTC)},
		{"empty", "", false, time.Time{}},
		{"zero epoch", "0", false, time.Time{}},
		{"overflowing epoch", "99999999999999999999999", false, time.Time{}},
		{"negative epoch", "-5", false, time.Time{}},
		{"slash date is ambiguous", "02/01/2026", false, time.Time{}},
		{"garbage", "mañana", false, time.Time{}},
	}
	for _, c := range cases {
		got, ok := parseTimestamp(c.in)
		if ok != c.ok {
			t.Errorf("%s: ok = %v, want %v", c.name, ok, c.ok)
			continue
		}
		if ok && !got.Equal(c.want) {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

func TestDayOfKeepsCalendarDayInUTC(t *testing.T) {
	in := time.Date(2026, 1, 5, 23, 45, 0, 0, time.FixedZone("UTC-5", -5*3600))
	got := dayOf(in)
	if want := time.Date(2026, 1, 6, 0, 0, 0, 0, time.UTC); !got.Equal(want) {
		t.Fatalf("dayOf = %v, want %v", got, want)
	}
}
