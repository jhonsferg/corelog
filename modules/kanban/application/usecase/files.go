package usecase

import (
	"bytes"
	"context"
	"encoding/hex"
	"io"
	"log/slog"
	"net/http"

	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/modules/kanban/domain"
)

// activityLimit is how many entries of the history are returned.
const activityLimit = 100

// record adds an entry to the history; it runs in the transaction of the change.
func (s *Service) record(ctx context.Context, boardID uuid.UUID, cardID *uuid.UUID, actor uuid.UUID, action, detail string) error {
	if runes := []rune(detail); len(runes) > 300 {
		detail = string(runes[:300])
	}
	return s.repo.Record(ctx, domain.Activity{
		ID: uuid.New(), BoardID: boardID, CardID: cardID, ActorID: &actor, Action: action, Detail: detail, CreatedAt: s.clock.Now(),
	})
}

// Activity returns the history of a board, or of one of its cards.
func (s *Service) Activity(ctx context.Context, userID, boardID uuid.UUID, cardID *uuid.UUID) ([]domain.Activity, error) {
	if _, _, err := s.access(ctx, userID, boardID, domain.RoleViewer, false); err != nil {
		return nil, err
	}
	return s.repo.Activity(ctx, boardID, cardID, activityLimit)
}

// Upload stores a file and attaches it to a card. The content type is read from the bytes.
func (s *Service) Upload(ctx context.Context, userID, cardID uuid.UUID, fileName string, data []byte) (domain.Attachment, error) {
	name, err := domain.CleanFileName(fileName)
	if err != nil {
		return domain.Attachment{}, err
	}
	if len(data) == 0 || len(data) > domain.MaxAttachmentSize {
		return domain.Attachment{}, domain.Invalid("file", "debe tener entre 1 byte y 10 MB")
	}
	// Checks the caller before writing anything to disk.
	card, err := s.Card(ctx, userID, cardID)
	if err != nil {
		return domain.Attachment{}, err
	}
	if _, _, err := s.access(ctx, userID, card.BoardID, domain.RoleEditor, false); err != nil {
		return domain.Attachment{}, err
	}
	id, key := uuid.New(), uuid.New()
	attachment := domain.Attachment{
		ID: id, CardID: cardID, FileName: name, ContentType: http.DetectContentType(data), Size: int64(len(data)),
		StorageKey: hex.EncodeToString(key[:]), UploadedBy: &userID, CreatedAt: s.clock.Now(),
	}
	if err := s.files.Save(ctx, attachment.StorageKey, bytes.NewReader(data)); err != nil {
		return domain.Attachment{}, err
	}
	_, err = s.withCard(ctx, userID, cardID, func(ctx context.Context, card *domain.Card) error {
		existing, err := s.repo.Attachments(ctx, cardID)
		if err != nil {
			return err
		}
		if len(existing) >= domain.MaxAttachmentsPerCard {
			return domain.ErrLimit
		}
		if err := s.repo.InsertAttachment(ctx, attachment); err != nil {
			return err
		}
		return s.record(ctx, card.BoardID, &cardID, userID, domain.ActionAttachmentAdded, name)
	})
	if err != nil {
		s.discard(ctx, attachment.StorageKey)
		return domain.Attachment{}, err
	}
	return attachment, nil
}

// Download opens the file of an attachment for anyone who can see its board. The caller closes it.
func (s *Service) Download(ctx context.Context, userID, attachmentID uuid.UUID) (domain.Attachment, io.ReadCloser, error) {
	attachment, err := s.repo.Attachment(ctx, attachmentID)
	if err != nil {
		return domain.Attachment{}, nil, err
	}
	if _, err := s.Card(ctx, userID, attachment.CardID); err != nil {
		if err == domain.ErrCardNotFound {
			err = domain.ErrAttachmentNotFound
		}
		return domain.Attachment{}, nil, err
	}
	file, err := s.files.Open(ctx, attachment.StorageKey)
	return attachment, file, err
}

// RemoveAttachment deletes an attachment and its file.
func (s *Service) RemoveAttachment(ctx context.Context, userID, attachmentID uuid.UUID) error {
	attachment, err := s.repo.Attachment(ctx, attachmentID)
	if err != nil {
		return err
	}
	_, err = s.withCard(ctx, userID, attachment.CardID, func(ctx context.Context, card *domain.Card) error {
		if err := s.repo.DeleteAttachment(ctx, attachmentID); err != nil {
			return err
		}
		return s.record(ctx, card.BoardID, &card.ID, userID, domain.ActionAttachmentRemoved, attachment.FileName)
	})
	if err == domain.ErrCardNotFound {
		return domain.ErrAttachmentNotFound
	}
	if err == nil {
		s.discard(ctx, attachment.StorageKey)
	}
	return err
}

// discard removes files that no row refers to any more. A failure only leaves an unused file behind.
func (s *Service) discard(ctx context.Context, keys ...string) {
	for _, key := range keys {
		if err := s.files.Delete(context.WithoutCancel(ctx), key); err != nil {
			slog.Warn("kanban: could not remove a file", "storage_key", key, "error", err)
		}
	}
}
