package http

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/modules/kanban/domain"
	"github.com/jhonsferg/corelog/platform/httpresponse"
)

// teamResponse is a team that has a role on a board.
type teamResponse struct {
	TeamID      uuid.UUID `json:"team_id"`
	Name        string    `json:"name"`
	Role        string    `json:"role"`
	MemberCount int       `json:"member_count"`
}

func (h *Handler) listTeams(w http.ResponseWriter, r *http.Request) {
	user, id, ok := target(w, r, domain.ErrBoardNotFound)
	if !ok {
		return
	}
	grants, err := h.service.TeamGrants(r.Context(), user, id)
	out := make([]teamResponse, len(grants))
	for i, g := range grants {
		out[i] = teamResponse{TeamID: g.TeamID, Name: g.Name, Role: g.Role.String(), MemberCount: g.MemberCount}
	}
	answer(w, http.StatusOK, out, err)
}

// teamOf returns the caller, the board and the team of the path. A malformed team id is not found.
func (h *Handler) teamOf(w http.ResponseWriter, r *http.Request) (user, board, team uuid.UUID, ok bool) {
	if user, board, ok = target(w, r, domain.ErrBoardNotFound); !ok {
		return
	}
	team, err := uuid.Parse(chi.URLParam(r, "team_id"))
	if err != nil {
		httpresponse.Error(w, domain.ErrTeamNotFound)
		return user, board, team, false
	}
	return user, board, team, true
}

func (h *Handler) setTeam(w http.ResponseWriter, r *http.Request) {
	user, board, team, ok := h.teamOf(w, r)
	if !ok {
		return
	}
	var in struct {
		Role string `json:"role"`
	}
	if !decode(w, r, &in) {
		return
	}
	answer(w, http.StatusNoContent, nil, h.service.SetTeamGrant(r.Context(), user, board, team, in.Role))
}

func (h *Handler) removeTeam(w http.ResponseWriter, r *http.Request) {
	user, board, team, ok := h.teamOf(w, r)
	if !ok {
		return
	}
	answer(w, http.StatusNoContent, nil, h.service.RemoveTeamGrant(r.Context(), user, board, team))
}
