package app

import (
	"testing"

	userdomain "github.com/jhonsferg/corelog/modules/user/domain"
)

func TestFederatedSignupMakesTheFirstAccountAdmin(t *testing.T) {
	if newAccountRole(0) != userdomain.RoleAdmin {
		t.Fatal("the first account of the installation must be an admin")
	}
	if newAccountRole(1) != userdomain.RoleUser {
		t.Fatal("later accounts are users")
	}
}
