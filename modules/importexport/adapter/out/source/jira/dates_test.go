package jira

import (
	"testing"
	"time"
)

func TestParseDateTime(t *testing.T) {
	cases := []struct {
		in   string
		want time.Time
		ok   bool
	}{
		{"02/Jan/26 9:15 AM", time.Date(2026, 1, 2, 9, 15, 0, 0, time.UTC), true},
		{"31/Dec/26 11:05 pm", time.Date(2026, 12, 31, 23, 5, 0, 0, time.UTC), true},
		{"2/Feb/26 15:04", time.Date(2026, 2, 2, 15, 4, 0, 0, time.UTC), true},
		{"15/Jan/26", time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC), true},
		{"15/Jan/2026 1:00 PM", time.Date(2026, 1, 15, 13, 0, 0, 0, time.UTC), true},
		{"2026-01-20T14:00:00+02:00", time.Date(2026, 1, 20, 12, 0, 0, 0, time.UTC), true},
		{"2026-01-20 14:00:00", time.Date(2026, 1, 20, 14, 0, 0, 0, time.UTC), true},
		{"2026-01-20 14:00", time.Date(2026, 1, 20, 14, 0, 0, 0, time.UTC), true},
		{"2026-01-21", time.Date(2026, 1, 21, 0, 0, 0, 0, time.UTC), true},
		{"31/12/2026 18:30", time.Date(2026, 12, 31, 18, 30, 0, 0, time.UTC), true},
		{"5/3/2026 18:30", time.Date(2026, 3, 5, 18, 30, 0, 0, time.UTC), true},
		{"5/3/2026", time.Date(2026, 3, 5, 0, 0, 0, 0, time.UTC), true},
		{"  ", time.Time{}, false},
		{"", time.Time{}, false},
		{"someday", time.Time{}, false},
	}
	for _, c := range cases {
		got, ok := parseDateTime(c.in)
		if ok != c.ok || (ok && !got.Equal(c.want)) {
			t.Errorf("parseDateTime(%q) = %v, %v; want %v, %v", c.in, got, ok, c.want, c.ok)
		}
	}
}

func TestCalendarDay(t *testing.T) {
	got := calendarDay(time.Date(2026, 1, 2, 23, 59, 59, 5, time.UTC))
	if want := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC); !got.Equal(want) {
		t.Errorf("calendarDay = %v, want %v", got, want)
	}
}
