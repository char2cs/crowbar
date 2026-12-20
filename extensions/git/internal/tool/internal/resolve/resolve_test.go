package resolve_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/port"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/resolve"
)

func TestNewResolverReportsAPortFailureFromItsDeps(t *testing.T) {
	built := newRig()
	built.threads.writeErr = errPort
	_, err := resolve.New(port.Deps{Reader: built.threads, Writer: built.threads}).Handle(worktreeCall(), `{"threadId":"t5"}`)
	if err == nil {
		t.Fatal("a failing port produced no error")
	}
	contains(t, problem.AsError(err).Message, "port down")
}
