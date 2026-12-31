package jira

import (
	"strings"
	"time"
)

// dateLayouts are the layouts of Jira exports. Created and Updated carry a time of day; Due Date only a day. Numeric
// dates are read day first, the Spanish and European convention, and month names are English as Jira writes them.
var dateLayouts = []string{
	"2/Jan/06 3:04 PM",
	"2/Jan/06 3:04 pm",
	"2/Jan/06 15:04",
	"2/Jan/06",
	"2/Jan/2006 3:04 PM",
	"2/Jan/2006",
	"2006-01-02T15:04:05Z07:00",
	"2006-01-02 15:04:05",
	"2006-01-02 15:04",
	"2006-01-02",
	"2/1/2006 15:04",
	"2/1/2006",
}

// parseDateTime reads one date cell and returns it in UTC. Jira writes no zone, so the time is taken as UTC. The bool
// is false when the cell is empty or no layout matches it.
func parseDateTime(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, false
	}
	for _, layout := range dateLayouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t.UTC(), true
		}
	}
	return time.Time{}, false
}

// calendarDay drops the time of day: the model keeps due and start dates as calendar days at 00:00 UTC.
func calendarDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}
