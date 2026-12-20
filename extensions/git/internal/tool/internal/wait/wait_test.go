package wait_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/port"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/wait"
)

func TestNewWaiterReportsAPortFailureFromItsDeps(t *testing.T) {
	built := newRig()
	built.threads.listErr = errPort
	_, err := wait.New(port.Deps{Reader: built.threads, Pending: built.pending}).Handle(worktreeCall(), `{}`)
	if err == nil {
		t.Fatal("a failing port produced no error")
	}
	contains(t, problem.AsError(err).Message, "port down")
}
