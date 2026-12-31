// Package domain holds the meeting rules that do not depend on any transport, database or media server: room kinds,
// slugs, passcodes, the waiting room state machine, roles and media grants.
package domain

import "github.com/jhonsferg/corelog/platform/apperror"

// The error catalogue. Codes are stable identifiers for clients; messages are Spanish and safe to show to users.
// Values are shared and immutable: never call WithDetails on them.
var (
	ErrNotFound  = apperror.WithCode(apperror.KindNotFound, "meeting.not_found", "Reunión no encontrada")
	ErrForbidden = apperror.WithCode(apperror.KindForbidden, "meeting.forbidden",
		"No tienes permisos para esta acción")
	ErrEnded      = apperror.WithCode(apperror.KindConflict, "meeting.ended", "La reunión ya ha terminado")
	ErrExpired    = apperror.WithCode(apperror.KindConflict, "meeting.expired", "El enlace de la reunión ha caducado")
	ErrNotStarted = apperror.WithCode(apperror.KindConflict, "meeting.not_started",
		"La reunión aún no ha comenzado")
	ErrLocked = apperror.WithCode(apperror.KindConflict, "meeting.locked",
		"La reunión está bloqueada por el anfitrión")
	ErrFull = apperror.WithCode(apperror.KindConflict, "meeting.full",
		"La reunión ha alcanzado el máximo de participantes")
	ErrPasscodeInvalid = apperror.WithCode(apperror.KindForbidden, "meeting.passcode_invalid",
		"Código de acceso incorrecto")
	ErrPasscodeLocked = apperror.WithCode(apperror.KindRateLimited, "meeting.passcode_locked",
		"Demasiados intentos. Inténtalo de nuevo más tarde")
	ErrLoginRequired = apperror.WithCode(apperror.KindForbidden, "meeting.login_required",
		"Esta reunión requiere iniciar sesión")
	ErrInvitationRequired = apperror.WithCode(apperror.KindForbidden, "meeting.invitation_required",
		"Esta reunión solo admite personas invitadas")
	ErrLobbyDenied = apperror.WithCode(apperror.KindForbidden, "meeting.lobby_denied",
		"El anfitrión no ha admitido tu solicitud")
	ErrLobbyExpired = apperror.WithCode(apperror.KindConflict, "meeting.lobby_expired",
		"La solicitud de acceso ha caducado")
	ErrLobbyState = apperror.WithCode(apperror.KindConflict, "meeting.lobby_state",
		"La solicitud ya fue resuelta")
	ErrTicketInvalid = apperror.WithCode(apperror.KindForbidden, "meeting.ticket_invalid",
		"Ticket de sala de espera no válido")
	ErrParticipantNotFound = apperror.WithCode(apperror.KindNotFound, "meeting.participant_not_found",
		"Participante no encontrado")
	ErrHostProtected = apperror.WithCode(apperror.KindConflict, "meeting.host_protected",
		"El anfitrión no puede retirarse ni cambiar de rol")
)

var (
	ErrBusyRoom = apperror.WithCode(apperror.KindConflict, "meeting.busy",
		"La reunión se está actualizando. Inténtalo de nuevo")
	ErrWebhookSignature = apperror.WithCode(apperror.KindUnauthorized, "meeting.webhook_signature",
		"Firma de webhook no válida")
	// ErrMediaUnavailable answers the endpoints that need the media server when the module runs without one.
	ErrMediaUnavailable = apperror.WithCode(apperror.KindInternal, "meeting.media_unavailable",
		"El servicio de videollamadas no está configurado en este servidor")
)

// Event types published through the outbox. They are the names other services subscribe to.
const (
	EventStarted           = "meeting.started"
	EventEnded             = "meeting.ended"
	EventParticipantJoined = "meeting.participant_joined"
)

// InvalidInput builds a validation error with a Spanish message for the caller to read.
func InvalidInput(message string) *apperror.Error {
	return apperror.WithCode(apperror.KindValidation, "meeting.invalid_input", message)
}
