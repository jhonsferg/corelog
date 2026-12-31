package domain

import (
	"strings"
	"testing"
)

func TestEffectiveRole(t *testing.T) {
	cases := []struct {
		name       string
		visibility Visibility
		orgRole    string
		grant      Role
		want       Role
	}{
		{"outsider keeps no access even with a grant", VisibilityOrg, "", RoleOwner, RoleNone},
		{"organization admin manages an organization board", VisibilityOrg, OrgAdmin, RoleNone, RoleOwner},
		{"member reads an organization board", VisibilityOrg, OrgMember, RoleNone, RoleViewer},
		{"member grant wins over visibility", VisibilityOrg, OrgMember, RoleEditor, RoleEditor},
		{"guest needs a grant", VisibilityOrg, OrgGuest, RoleNone, RoleNone},
		{"organization owner does not see a private board", VisibilityPrivate, OrgOwner, RoleNone, RoleNone},
		{"private board member", VisibilityPrivate, OrgMember, RoleViewer, RoleViewer},
		{"commenter grant on a private board", VisibilityPrivate, OrgMember, RoleCommenter, RoleCommenter},
		{"member with a commenter grant keeps the higher viewer role", VisibilityOrg, OrgMember, RoleCommenter, RoleCommenter},
		{"guest with a commenter grant", VisibilityOrg, OrgGuest, RoleCommenter, RoleCommenter},
	}
	for _, c := range cases {
		if got := EffectiveRole(c.visibility, c.orgRole, c.grant); got != c.want {
			t.Errorf("%s: got %d, want %d", c.name, got, c.want)
		}
	}
}

func TestBoardValidate(t *testing.T) {
	valid := Board{Name: "  Ventas ", Visibility: VisibilityOrg, Background: DefaultBackground}
	if err := valid.Validate(); err != nil || valid.Name != "Ventas" {
		t.Fatalf("valid board: name %q, err %v", valid.Name, err)
	}
	for name, mutate := range map[string]func(*Board){
		"blank name":       func(b *Board) { b.Name = "  " },
		"long name":        func(b *Board) { b.Name = strings.Repeat("a", MaxNameLen+1) },
		"long description": func(b *Board) { b.Description = strings.Repeat("a", MaxBoardDescriptionLen+1) },
		"visibility":       func(b *Board) { b.Visibility = "public" },
		"background":       func(b *Board) { b.Background = "gold" },
	} {
		b := valid
		mutate(&b)
		if b.Validate() == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}

func TestParseRole(t *testing.T) {
	if role, ok := ParseRole("editor"); !ok || role != RoleEditor || role.String() != "editor" {
		t.Fatalf("editor = %d %v", role, ok)
	}
	if role, ok := ParseRole("commenter"); !ok || role != RoleCommenter || role.String() != "commenter" {
		t.Fatalf("commenter = %d %v", role, ok)
	}
	if _, ok := ParseRole("admin"); ok {
		t.Fatal("admin was accepted")
	}
}

func TestRoleOrder(t *testing.T) {
	if RoleViewer >= RoleCommenter || RoleCommenter >= RoleEditor || RoleEditor >= RoleOwner {
		t.Fatal("roles are not ordered viewer < commenter < editor < owner")
	}
}

func TestGrantableToTeam(t *testing.T) {
	for _, role := range []Role{RoleViewer, RoleCommenter, RoleEditor} {
		if !GrantableToTeam(role) {
			t.Errorf("%s is not grantable to a team", role)
		}
	}
	for _, role := range []Role{RoleNone, RoleOwner} {
		if GrantableToTeam(role) {
			t.Errorf("role %d is grantable to a team", role)
		}
	}
}
