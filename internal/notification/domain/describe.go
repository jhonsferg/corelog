package domain

import (
	"strings"
	"unicode/utf8"
)

// maxMessageRunes is the length limit of a stored notification message.
const maxMessageRunes = 300

// Describe returns the in-app text of an event. Empty parts are left out.
func Describe(event Event, key, summary, actor, detail string) string {
	who := strings.TrimSpace(actor)
	if who == "" {
		who = "Someone"
	}
	target := strings.TrimSpace(key)
	if s := strings.TrimSpace(summary); s != "" {
		if target != "" {
			target += ": " + s
		} else {
			target = s
		}
	}
	if target == "" {
		target = "an issue"
	}
	var text string
	switch event {
	case EventIssueCreated:
		text = who + " created " + target
	case EventIssueAssigned:
		text = "You were assigned the issue: " + target
	case EventIssueCommented:
		text = who + " commented on " + target
	case EventIssueMentioned:
		text = who + " mentioned you in " + target
	case EventIssueTransitioned:
		text = who + " changed the status of " + target
	case EventIssueResolved:
		text = who + " resolved " + target
	case EventIssueUpdated:
		text = who + " updated " + target
	case EventCommentEdited:
		text = who + " edited a comment on " + target
	case EventWorklogLogged:
		text = who + " logged time on " + target
	case EventVersionReleased:
		text = who + " released the version"
	case EventSprintStarted:
		text = who + " started the sprint"
	case EventSprintCompleted:
		text = who + " completed the sprint"
	case EventFilterSubscription:
		text = "Results of your subscribed filter"
	default:
		text = who + " made a change in " + target
	}
	if d := strings.TrimSpace(detail); d != "" {
		text += " (" + d + ")"
	}
	return Truncate(text, maxMessageRunes)
}

// Truncate cuts text to max runes, ending with an ellipsis when it was cut.
func Truncate(text string, max int) string {
	if utf8.RuneCountInString(text) <= max {
		return text
	}
	runes := []rune(text)
	return string(runes[:max-1]) + "…"
}
