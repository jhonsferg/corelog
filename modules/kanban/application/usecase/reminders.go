package usecase

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/modules/kanban/application/port"
)

const (
	kindDue = "kanban.due"

	// reminderWindow is how far ahead of now a due date starts to be reminded.
	reminderWindow = 24 * time.Hour
	// reminderBatch bounds the assignees checked by one run; the next run continues with the rest.
	reminderBatch = 500
)

// SendDueReminders tells each assignee of an open card whose due date is within reminderWindow of now, or already
// passed, that the card is due. A due date counts from the start of its day in UTC. An assignee is reminded once per
// due date: a changed due date allows a new reminder. Assignees who cannot see the board are skipped.
//
// A reminder is recorded before it is sent, so a failed delivery is not retried and a restart never sends it again.
// Several instances can run this at the same time: each reminder is recorded by one of them only.
func (s *Service) SendDueReminders(ctx context.Context, now time.Time) error {
	deadline := now.UTC().Add(reminderWindow)
	due, err := s.repo.DueReminders(ctx, deadline, reminderBatch)
	if err != nil {
		return err
	}
	for _, d := range due {
		if err := ctx.Err(); err != nil {
			return err
		}
		s.sendReminder(ctx, d, deadline, now.UTC())
	}
	return nil
}

// sendReminder records and sends one reminder. Failures are logged: the run goes on with the other assignees.
func (s *Service) sendReminder(ctx context.Context, d port.DueReminder, deadline, now time.Time) {
	if len(s.visibleTo(ctx, d.BoardID, []uuid.UUID{d.UserID})) == 0 {
		return
	}
	dueDate, claimed, err := s.repo.ClaimReminder(ctx, d.CardID, d.UserID, deadline, now)
	if err != nil {
		slog.Warn("kanban: could not record a due date reminder", "card_id", d.CardID, "user_id", d.UserID, "err", err)
		return
	}
	if !claimed {
		return
	}
	message := cardMessage("Vence el "+dueDate+" la tarjeta «", d.Title)
	s.notifyUsers(ctx, []uuid.UUID{d.UserID}, kindDue, message, cardLink(d.BoardID, d.CardID))
}
