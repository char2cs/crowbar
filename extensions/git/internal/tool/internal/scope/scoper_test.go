package scope_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/port"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/scope"
)

func TestNewScoperReportsAPortFailureFromItsDeps(t *testing.T) {
	built := newRig()
	built.scopes.err = errPort
	_, err := scope.New(port.Deps{Scopes: built.scopes}).Tool(worktreeCall(), `{}`)
	if err == nil {
		t.Fatal("a failing port produced no error")
	}
	contains(t, problem.AsError(err).Message, "port down")
}
