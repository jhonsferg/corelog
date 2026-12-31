// Package http is the inbound HTTP adapter of the meeting module: the REST API under /meetings and the LiveKit
// webhook receiver. It maps requests to use cases and use case results to JSON; it holds no meeting rules.
package http

import (
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/modules/meeting/application/port"
)

// createRoomRequest is the body of POST /meetings.
type createRoomRequest struct {
	OrganizationID  string     `json:"organization_id"`
	Kind            string     `json:"kind"`
	Title           string     `json:"title"`
	StartsAt        *time.Time `json:"starts_at,omitempty"`
	EndsAt          *time.Time `json:"ends_at,omitempty"`
	LobbyPolicy     string     `json:"lobby_policy,omitempty"`
	GuestPolicy     string     `json:"guest_policy,omitempty"`
	Passcode        string     `json:"passcode,omitempty"`
	Locked          bool       `json:"locked,omitempty"`
	MaxParticipants int        `json:"max_participants,omitempty"`
	ProjectID       string     `json:"project_id,omitempty"`
	CalendarEventID string     `json:"calendar_event_id,omitempty"`
}

// roomResponse is a room as the authenticated API returns it. The join URL is the public link of the room.
type roomResponse struct {
	ID              uuid.UUID  `json:"id"`
	Slug            string     `json:"slug"`
	Kind            string     `json:"kind"`
	Title           string     `json:"title"`
	Status          string     `json:"status"`
	JoinURL         string     `json:"join_url"`
	StartsAt        *time.Time `json:"starts_at,omitempty"`
	ExpiresAt       *time.Time `json:"expires_at,omitempty"`
	LobbyPolicy     string     `json:"lobby_policy"`
	GuestPolicy     string     `json:"guest_policy"`
	Locked          bool       `json:"locked"`
	HasPasscode     bool       `json:"has_passcode"`
	MaxParticipants int        `json:"max_participants"`
}

func toRoomResponse(v port.RoomView) roomResponse {
	r := v.Room
	return roomResponse{
		ID:              r.ID,
		Slug:            r.Slug,
		Kind:            string(r.Kind),
		Title:           r.Title,
		Status:          string(v.Status),
		JoinURL:         v.JoinURL,
		StartsAt:        r.StartsAt,
		ExpiresAt:       r.ExpiresAt,
		LobbyPolicy:     string(r.LobbyPolicy),
		GuestPolicy:     string(r.GuestPolicy),
		Locked:          r.Locked,
		HasPasscode:     r.HasPasscode(),
		MaxParticipants: r.MaxParticipants,
	}
}

// preflightResponse is the public view of a room. It carries no participant or organization data.
type preflightResponse struct {
	Title            string `json:"title"`
	Kind             string `json:"kind"`
	Status           string `json:"status"`
	RequiresLogin    bool   `json:"requires_login"`
	RequiresPasscode bool   `json:"requires_passcode"`
	AcceptsGuests    bool   `json:"accepts_guests"`
	LobbyRequired    bool   `json:"lobby_required"`
}

// joinResponse is returned by the join endpoints. Status is "pending" (202, with the lobby ticket) or "joined" (200,
// with the media token).
type joinResponse struct {
	Status        string     `json:"status"`
	RequestID     *uuid.UUID `json:"request_id,omitempty"`
	LobbyTicket   string     `json:"lobby_ticket,omitempty"`
	WSURL         string     `json:"ws_url,omitempty"`
	Token         string     `json:"token,omitempty"`
	ExpiresAt     *time.Time `json:"expires_at,omitempty"`
	ParticipantID *uuid.UUID `json:"participant_id,omitempty"`
}

func toJoinResponse(res port.JoinResult) (int, joinResponse) {
	if res.Pending {
		id := res.RequestID
		return http.StatusAccepted, joinResponse{Status: "pending", RequestID: &id, LobbyTicket: res.Ticket}
	}
	pid := res.ParticipantID
	exp := res.ExpiresAt
	return http.StatusOK, joinResponse{
		Status:        "joined",
		WSURL:         res.SignalURL,
		Token:         res.Token,
		ExpiresAt:     &exp,
		ParticipantID: &pid,
	}
}

// knockRequest is the body of POST /meetings/{slug}/knock.
type knockRequest struct {
	Name     string `json:"name"`
	Passcode string `json:"passcode,omitempty"`
}

// knockResponse is the lobby request created by a knock. The ticket is shown once.
type knockResponse struct {
	RequestID   uuid.UUID `json:"request_id"`
	LobbyTicket string    `json:"lobby_ticket"`
	Status      string    `json:"status"`
}

// lobbyJoinRequest is the body of POST /meetings/{slug}/lobby/join.
type lobbyJoinRequest struct {
	LobbyTicket string `json:"lobby_ticket"`
}

// participantResponse is a participant as moderators see it.
type participantResponse struct {
	ID        uuid.UUID  `json:"id"`
	Name      string     `json:"name"`
	Role      string     `json:"role"`
	IsGuest   bool       `json:"is_guest"`
	JoinedAt  *time.Time `json:"joined_at,omitempty"`
	Connected bool       `json:"connected"`
}

func toParticipantResponses(in []port.ParticipantView) []participantResponse {
	out := make([]participantResponse, 0, len(in))
	for _, p := range in {
		out = append(out, participantResponse{
			ID: p.ID, Name: p.Name, Role: string(p.Role), IsGuest: p.IsGuest, JoinedAt: p.JoinedAt,
			Connected: p.Connected,
		})
	}
	return out
}

// roleRequest is the body of PUT /meetings/{slug}/participants/{id}/role.
type roleRequest struct {
	Role string `json:"role"`
}

// muteRequest is the body of POST /meetings/{slug}/participants/{id}/mute.
type muteRequest struct {
	Source string `json:"source"`
}

// lobbyRequestResponse is a request waiting in the lobby, as the host sees it. It never carries the ticket.
type lobbyRequestResponse struct {
	ID          uuid.UUID `json:"id"`
	DisplayName string    `json:"display_name"`
	CreatedAt   time.Time `json:"created_at"`
}

func toLobbyRequestResponses(in []port.LobbyRequestRow) []lobbyRequestResponse {
	out := make([]lobbyRequestResponse, 0, len(in))
	for _, r := range in {
		out = append(out, lobbyRequestResponse{ID: r.ID, DisplayName: r.Name, CreatedAt: r.RequestedAt})
	}
	return out
}

// lobbyStatusResponse is the state of a lobby request seen by its holder.
type lobbyStatusResponse struct {
	Status string `json:"status"`
}
