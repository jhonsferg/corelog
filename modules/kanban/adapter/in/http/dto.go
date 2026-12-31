package http

import (
	"time"

	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/modules/kanban/application/usecase"
	"github.com/jhonsferg/corelog/modules/kanban/domain"
)

type boardResponse struct {
	ID             uuid.UUID `json:"id"`
	OrganizationID uuid.UUID `json:"organization_id"`
	Name           string    `json:"name"`
	Description    string    `json:"description"`
	Visibility     string    `json:"visibility"`
	Background     string    `json:"background"`
	Role           string    `json:"role"`
	Archived       bool      `json:"archived"`
	Version        int       `json:"version"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type contentResponse struct {
	boardResponse
	Lists  []listResponse  `json:"lists"`
	Labels []labelResponse `json:"labels"`
}

type listResponse struct {
	ID       uuid.UUID      `json:"id"`
	BoardID  uuid.UUID      `json:"board_id"`
	Name     string         `json:"name"`
	Archived bool           `json:"archived"`
	Cards    []cardResponse `json:"cards"`
}

type cardResponse struct {
	ID          uuid.UUID `json:"id"`
	BoardID     uuid.UUID `json:"board_id"`
	ListID      uuid.UUID `json:"list_id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Archived    bool      `json:"archived"`
	Version     int       `json:"version"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	DueDate      *string     `json:"due_date"`
	Done         bool        `json:"done"`
	LabelIDs     []uuid.UUID `json:"label_ids"`
	AssigneeIDs  []uuid.UUID `json:"assignee_ids"`
	Tasks        int         `json:"tasks"`
	TasksDone    int         `json:"tasks_done"`
	CommentCount int         `json:"comment_count"`
	Files        int         `json:"files"`
}

type memberResponse struct {
	UserID uuid.UUID `json:"user_id"`
	Name   string    `json:"name"`
	Role   string    `json:"role"`
}

func toBoard(v usecase.BoardView) boardResponse {
	b := v.Board
	return boardResponse{
		ID: b.ID, OrganizationID: b.OrganizationID, Name: b.Name, Description: b.Description,
		Visibility: string(b.Visibility), Background: b.Background, Role: v.Role.String(),
		Archived: b.ArchivedAt != nil, Version: b.Version, CreatedAt: b.CreatedAt, UpdatedAt: b.UpdatedAt,
	}
}

func toList(l domain.List) listResponse {
	return listResponse{ID: l.ID, BoardID: l.BoardID, Name: l.Name, Archived: l.ArchivedAt != nil, Cards: []cardResponse{}}
}

func toCard(c domain.Card) cardResponse {
	return cardResponse{
		ID: c.ID, BoardID: c.BoardID, ListID: c.ListID, Title: c.Title, Description: c.Description,
		Archived: c.ArchivedAt != nil, Version: c.Version, CreatedAt: c.CreatedAt, UpdatedAt: c.UpdatedAt,
		DueDate: c.DueDate, Done: c.Done, LabelIDs: ids(c.LabelIDs), AssigneeIDs: ids(c.AssigneeIDs),
		Tasks: c.Tasks, TasksDone: c.TasksDone, CommentCount: c.CommentCount, Files: c.Files,
	}
}

// ids never serialises as null.
func ids(values []uuid.UUID) []uuid.UUID {
	if values == nil {
		return []uuid.UUID{}
	}
	return values
}

// toContent nests the cards in their lists; both arrive in order.
func toContent(content usecase.BoardContent) contentResponse {
	out := contentResponse{boardResponse: toBoard(content.BoardView), Lists: make([]listResponse, len(content.Lists)), Labels: make([]labelResponse, len(content.Labels))}
	for i, l := range content.Labels {
		out.Labels[i] = toLabel(l)
	}
	index := make(map[uuid.UUID]int, len(content.Lists))
	for i, l := range content.Lists {
		out.Lists[i] = toList(l)
		index[l.ID] = i
	}
	for _, c := range content.Cards {
		if i, ok := index[c.ListID]; ok {
			out.Lists[i].Cards = append(out.Lists[i].Cards, toCard(c))
		}
	}
	return out
}
