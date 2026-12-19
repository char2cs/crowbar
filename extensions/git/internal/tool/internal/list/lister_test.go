package list_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/list"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/port"
)

func TestNewListerReportsAPortFailureFromItsDeps(t *testing.T) {
	built := newRig()
	built.threads.listErr = errPort
	_, err := list.New(port.Deps{Reader: built.threads}).Handle(worktreeCall(), `{}`)
	if err == nil {
		t.Fatal("a failing port produced no error")
	}
	contains(t, problem.AsError(err).Message, "port down")
}
