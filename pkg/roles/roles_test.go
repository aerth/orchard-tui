package roles_test

import (
	"testing"

	"github.com/aerth/orchard-tui/pkg/roles"
)

func TestList(t *testing.T) {
	roles := roles.List()
	for _, role := range roles {
		t.Log(role)
	}
}
