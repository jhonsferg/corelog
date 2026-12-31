package domain

// Role is the role of a person in a meeting. It decides the moderation controls and the media permissions.
type Role string

const (
	RoleHost   Role = "host"
	RoleCohost Role = "cohost"
	RoleMember Role = "member"
	RoleGuest  Role = "guest"
)

// Valid reports whether r is a known role.
func (r Role) Valid() bool {
	switch r {
	case RoleHost, RoleCohost, RoleMember, RoleGuest:
		return true
	}
	return false
}

// CanModerate reports whether the role may mute, remove, lock and admit.
func (r Role) CanModerate() bool { return r == RoleHost || r == RoleCohost }

// CanEnd reports whether the role may end the meeting for everyone. Only the host may.
func (r Role) CanEnd() bool { return r == RoleHost }

// AssignableByHost lists the roles a host may give to another person. Host is never assigned: it belongs to the owner.
func AssignableByHost(r Role) bool {
	return r == RoleCohost || r == RoleMember || r == RoleGuest
}

// ResolveRole returns the role a signed-in person has in a room: the owner is the host, an invitation row sets the role
// otherwise, and organization members without an invitation are members.
func ResolveRole(isOwner bool, invited Role, hasInvitation bool) Role {
	if isOwner {
		return RoleHost
	}
	if hasInvitation && invited.Valid() {
		return invited
	}
	return RoleMember
}
