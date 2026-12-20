package post_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/port"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/post"
)

func TestNewPosterReportsAPortFailureFromItsDeps(t *testing.T) {
	built := newRig()
	built.scopes.err = errPort
	_, err := post.New(port.Deps{Scopes: built.scopes, Writer: built.threads}).Handle(worktreeCall(), postArgsFor("a.go", 1, 1, "right", "b"))
	if err == nil {
		t.Fatal("a failing port produced no error")
	}
	contains(t, problem.AsError(err).Message, "port down")
}
