package port

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// DueReminder is an assignee of a card that is due before a deadline and may need a reminder.
type DueReminder struct {
	CardID  uuid.UUID
	BoardID uuid.UUID
	UserID  uuid.UUID
	Title   string
}

// Reminders stores the due date reminders sent to the assignees of the cards.
type Reminders interface {
	// DueReminders returns up to limit assignees of open cards that are due before deadline and were not yet
	// reminded of their current due date. Cards of archived boards are skipped.
	DueReminders(ctx context.Context, deadline time.Time, limit int) ([]DueReminder, error)
	// ClaimReminder records that the assignee is reminded of the current due date of the card, when the card
	// is still open and due before deadline and the assignee was not reminded of that date yet. It reports
	// the due date (DateLayout) and true only to the caller that recorded it, so a reminder is never sent twice.
	ClaimReminder(ctx context.Context, cardID, userID uuid.UUID, deadline, at time.Time) (string, bool, error)
}
