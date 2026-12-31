package domain

import (
	"path"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/platform/apperror"
)

// Limits of attachments.
const (
	MaxAttachmentSize     = 10 << 20
	MaxAttachmentsPerCard = 50
	maxFileNameLen        = 255
)

// Attachment is a file of a card.
type Attachment struct {
	ID          uuid.UUID
	CardID      uuid.UUID
	FileName    string
	ContentType string
	Size        int64
	StorageKey  string
	UploadedBy  *uuid.UUID
	CreatedAt   time.Time
}

// Actions recorded in the history of a board.
const (
	ActionListCreated       = "list.created"
	ActionCardCreated       = "card.created"
	ActionCardRenamed       = "card.renamed"
	ActionCardMoved         = "card.moved"
	ActionCardArchived      = "card.archived"
	ActionCardRestored      = "card.restored"
	ActionCardDeleted       = "card.deleted"
	ActionCardDue           = "card.due"
	ActionCardAssigned      = "card.assigned"
	ActionCommentAdded      = "comment.added"
	ActionAttachmentAdded   = "attachment.added"
	ActionAttachmentRemoved = "attachment.removed"
)

// Activity is one entry of the history of a board. Detail names what the action was about.
type Activity struct {
	ID        uuid.UUID
	BoardID   uuid.UUID
	CardID    *uuid.UUID
	ActorID   *uuid.UUID
	ActorName string
	Action    string
	Detail    string
	CreatedAt time.Time
}

// ErrAttachmentNotFound reports a missing attachment.
var ErrAttachmentNotFound = apperror.WithCode(apperror.KindNotFound, "kanban.attachment_not_found", "El adjunto no existe")

// CleanFileName keeps only the last element of a client path and drops control characters.
func CleanFileName(name string) (string, error) {
	name = path.Base(strings.ReplaceAll(name, `\`, "/"))
	name = strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, name))
	if name == "" || name == "." || name == ".." || name == "/" {
		return "", Invalid("file", "el nombre del archivo no es válido")
	}
	if utf8.RuneCountInString(name) > maxFileNameLen {
		return "", Invalid("file", "el nombre del archivo es demasiado largo")
	}
	return name, nil
}

// Template is a built-in board layout: the lists that a new board starts with.
type Template struct {
	Key         string
	Name        string
	Description string
	Lists       []string
}

// Templates returns the gallery in display order.
func Templates() []Template {
	return []Template{
		{Key: "tareas-equipo", Name: "Tareas del equipo", Description: "El trabajo diario en tres columnas.", Lists: []string{"Por hacer", "En curso", "Hecho"}},
		{Key: "sprint-ligero", Name: "Sprint ligero", Description: "Una semana de trabajo sin ceremonias.", Lists: []string{"Pendiente", "Esta semana", "En curso", "Hecho"}},
		{Key: "seguimiento-clientes", Name: "Seguimiento de clientes", Description: "Cada oportunidad desde el primer contacto hasta el cierre.", Lists: []string{"Prospectos", "Contactados", "Propuesta enviada", "Cerrados"}},
		{Key: "plan-contenidos", Name: "Plan de contenidos", Description: "Piezas desde la idea hasta la publicación.", Lists: []string{"Ideas", "Redactando", "Revisión", "Publicado"}},
		{Key: "onboarding-personal", Name: "Incorporación de personal", Description: "La llegada de cada persona nueva.", Lists: []string{"Antes de empezar", "Primera semana", "Primer mes", "Completado"}},
	}
}

// FindTemplate returns the template with the key.
func FindTemplate(key string) (Template, bool) {
	for _, t := range Templates() {
		if t.Key == key {
			return t, true
		}
	}
	return Template{}, false
}
