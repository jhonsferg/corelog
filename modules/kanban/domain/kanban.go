// Package domain holds the rules of the Kanban boards: who may do what and which data is valid.
package domain

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/platform/apperror"
)

// Limits of the stored data.
const (
	MaxNameLen             = 120
	MaxBoardDescriptionLen = 2000
	MaxCardTitleLen        = 200
	MaxCardDescriptionLen  = 10000
	MaxListsPerBoard       = 100
	MaxCardsPerList        = 1000
)

// Visibility says who sees a board without being one of its members.
type Visibility string

// The visibility values.
const (
	VisibilityPrivate Visibility = "private"
	VisibilityOrg     Visibility = "org"
)

var backgrounds = map[string]bool{
	"green": true, "yellow": true, "orange": true, "red": true, "purple": true,
	"blue": true, "sky": true, "lime": true, "pink": true, "black": true,
}

// DefaultBackground is the background of a new board.
const DefaultBackground = "blue"

// Role is the access of a user to a board. A higher role includes the lower ones.
type Role int

// The roles, lowest first: a viewer reads, a commenter also comments and edits its own comments, an editor
// changes the content of the board, and an owner also manages it and its people. RoleNone does not reveal it.
const (
	RoleNone Role = iota
	RoleViewer
	RoleCommenter
	RoleEditor
	RoleOwner
)

var roleNames = map[Role]string{RoleViewer: "viewer", RoleCommenter: "commenter", RoleEditor: "editor", RoleOwner: "owner"}

// String returns the stored name of the role.
func (r Role) String() string { return roleNames[r] }

// ParseRole reads a role name.
func ParseRole(s string) (Role, bool) {
	for role, name := range roleNames {
		if name == s {
			return role, true
		}
	}
	return RoleNone, false
}

// GrantableToTeam reports whether a team may be given the role. Teams never own a board.
func GrantableToTeam(role Role) bool {
	return role == RoleViewer || role == RoleCommenter || role == RoleEditor
}

// TeamGrant is the role a team of the board has on it.
type TeamGrant struct {
	TeamID      uuid.UUID
	Name        string
	Role        Role
	MemberCount int
}

// Organization roles, as stored in organization_members. An empty value means "not a member".
const (
	OrgOwner  = "owner"
	OrgAdmin  = "admin"
	OrgMember = "member"
	OrgGuest  = "guest"
)

// EffectiveRole is the role of a user on a board, given their organization role and their board grant.
// Nobody outside the organization has access. On a board visible to the organization, its owners and
// administrators manage it and its members can read it. A private board is only for its members.
func EffectiveRole(visibility Visibility, orgRole string, grant Role) Role {
	if orgRole == "" {
		return RoleNone
	}
	role := grant
	if visibility != VisibilityOrg {
		return role
	}
	switch orgRole {
	case OrgOwner, OrgAdmin:
		return RoleOwner
	case OrgMember:
		return max(role, RoleViewer)
	}
	return role
}

// CanCreateBoard reports whether the organization role may create boards. Guests may not.
func CanCreateBoard(orgRole string) bool {
	return orgRole == OrgOwner || orgRole == OrgAdmin || orgRole == OrgMember
}

// Board is a board of one organization.
type Board struct {
	ID             uuid.UUID
	OrganizationID uuid.UUID
	Name           string
	Description    string
	Visibility     Visibility
	Background     string
	ArchivedAt     *time.Time
	Version        int
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// List is a column of a board.
type List struct {
	ID         uuid.UUID
	BoardID    uuid.UUID
	Name       string
	Rank       string
	ArchivedAt *time.Time
}

// Card is a card of a list.
type Card struct {
	ID          uuid.UUID
	BoardID     uuid.UUID
	ListID      uuid.UUID
	Rank        string
	Title       string
	Description string
	ArchivedAt  *time.Time
	Version     int
	CreatedAt   time.Time
	UpdatedAt   time.Time
	// DueDate is a calendar day (DateLayout), or nil.
	DueDate *string
	Done    bool

	LabelIDs     []uuid.UUID
	AssigneeIDs  []uuid.UUID
	Tasks        int
	TasksDone    int
	CommentCount int
	Files        int
}

// Member is a user with a role on a board.
type Member struct {
	UserID uuid.UUID
	Name   string
	Role   Role
}

// Errors of the module. The messages are shown to users.
var (
	ErrBoardNotFound  = apperror.WithCode(apperror.KindNotFound, "kanban.board_not_found", "El tablero no existe")
	ErrListNotFound   = apperror.WithCode(apperror.KindNotFound, "kanban.list_not_found", "La lista no existe")
	ErrCardNotFound   = apperror.WithCode(apperror.KindNotFound, "kanban.card_not_found", "La tarjeta no existe")
	ErrMemberNotFound = apperror.WithCode(apperror.KindNotFound, "kanban.member_not_found", "La persona no es miembro del tablero")
	ErrForbidden      = apperror.WithCode(apperror.KindForbidden, "kanban.forbidden", "No tienes permiso para realizar esta acción")
	ErrVersion        = apperror.WithCode(apperror.KindConflict, "kanban.version_conflict", "Otra persona lo modificó; recarga y vuelve a intentarlo")
	ErrArchived       = apperror.WithCode(apperror.KindConflict, "kanban.archived", "Está archivado; recupéralo para modificarlo")
	ErrLimit          = apperror.WithCode(apperror.KindConflict, "kanban.limit_reached", "Se alcanzó el número máximo de elementos")
	ErrLastOwner      = apperror.WithCode(apperror.KindConflict, "kanban.last_owner", "El tablero debe conservar al menos un propietario")
	ErrGuestOwner     = apperror.WithCode(apperror.KindValidation, "kanban.guest_owner", "Los invitados no pueden ser propietarios")
	// ErrTeamNotFound is also the answer for a team of another organization, so that it does not reveal the team exists.
	ErrTeamNotFound      = apperror.WithCode(apperror.KindNotFound, "kanban.team_not_found", "El equipo no existe")
	ErrTeamGrantNotFound = apperror.WithCode(apperror.KindNotFound, "kanban.team_grant_not_found", "El equipo no tiene acceso al tablero")
)

// Invalid reports one field that breaks a rule.
func Invalid(field, message string) error {
	return apperror.WithCode(apperror.KindValidation, "kanban.validation", "Revisa los datos enviados").
		WithDetails(apperror.FieldError{Field: field, Message: message})
}

// CleanName trims a required name or title and checks its length.
func CleanName(field, value string, maxLen int) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", Invalid(field, "es obligatorio")
	}
	if utf8.RuneCountInString(value) > maxLen {
		return "", Invalid(field, "es demasiado largo")
	}
	return value, nil
}

// CheckText checks the length of an optional text.
func CheckText(field, value string, maxLen int) error {
	if utf8.RuneCountInString(value) > maxLen {
		return Invalid(field, "es demasiado largo")
	}
	return nil
}

// Validate cleans the name and checks every editable field of the board.
func (b *Board) Validate() error {
	name, err := CleanName("name", b.Name, MaxNameLen)
	if err != nil {
		return err
	}
	b.Name = name
	if err := CheckText("description", b.Description, MaxBoardDescriptionLen); err != nil {
		return err
	}
	if b.Visibility != VisibilityPrivate && b.Visibility != VisibilityOrg {
		return Invalid("visibility", "debe ser private u org")
	}
	if !backgrounds[b.Background] {
		return Invalid("background", "no es un color válido")
	}
	return nil
}
