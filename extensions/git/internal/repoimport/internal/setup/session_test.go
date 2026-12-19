package setup_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/locale"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/setup"
)

type spacesStub struct{}

func (spacesStub) Get(id string) (
	space locale.Space,
	err error,
) {
	return locale.Space{ID: id}, nil
}

func (spacesStub) List() []locale.Space {
	return []locale.Space{{ID: "space-1"}}
}

func TestNewSessionKeepsItsDependencies(t *testing.T) {
	session := setup.NewSession(setup.Deps{Spaces: spacesStub{}})
	if got := session.Deps.Spaces.List(); len(got) != 1 || got[0].ID != "space-1" {
		t.Fatalf("spaces = %v", got)
	}
}
