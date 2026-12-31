package usecase

import (
	"context"
	"fmt"
	"log/slog"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/modules/kanban/domain"
)

const (
	kindAssigned = "kanban.assigned"
	kindComment  = "kanban.comment"

	// maxNotifyTextLen bounds the message and the link of a notification.
	maxNotifyTextLen = 300

	assignedPrefix = "Te asignaron la tarjeta «"
	commentPrefix  = "Nuevo comentario en la tarjeta «"
)

// cardMessage is prefix, the title of the card between «» and the closing mark, cut so the text fits.
func cardMessage(prefix, title string) string {
	room := maxNotifyTextLen - utf8.RuneCountInString(prefix) - utf8.RuneCountInString("»")
	if utf8.RuneCountInString(title) > room {
		title = string([]rune(title)[:room])
	}
	return prefix + title + "»"
}

// cardLink points to the card on its board.
func cardLink(boardID, cardID uuid.UUID) string {
	return fmt.Sprintf("/kanban/%s?card=%s", boardID, cardID)
}

// visibleTo keeps the users who can still see the board. Users who cannot are skipped; other failures are logged.
func (s *Service) visibleTo(ctx context.Context, boardID uuid.UUID, users []uuid.UUID) []uuid.UUID {
	out := make([]uuid.UUID, 0, len(users))
	for _, id := range users {
		_, _, err := s.access(ctx, id, boardID, domain.RoleViewer, false)
		switch err {
		case nil:
			out = append(out, id)
		case domain.ErrBoardNotFound:
		default:
			slog.Warn("kanban: could not check who can see the board for a notification", "board_id", boardID, "user_id", id, "err", err)
		}
	}
	return out
}

// notifyUsers sends the notification to each user. A failure is logged and never reported to the caller.
func (s *Service) notifyUsers(ctx context.Context, users []uuid.UUID, kind, message, link string) {
	if s.notifier == nil {
		return
	}
	for _, id := range users {
		if err := s.notifier.Notify(ctx, id, kind, message, link); err != nil {
			slog.Warn("kanban: notification not delivered", "kind", kind, "user_id", id, "err", err)
		}
	}
}
