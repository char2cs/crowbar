package setup_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/setup"
)

type namesStub struct{}

func (namesStub) Short() string { return "abcd0000" }

func TestNewSessionKeepsItsDependencies(t *testing.T) {
	session := setup.NewSession(setup.Deps{Names: namesStub{}})
	if got := session.Deps.Names.Short(); got != "abcd0000" {
		t.Fatalf("names = %q", got)
	}
}
