package importworld

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport"
	"github.com/char2cs/crowbar/extensions/git/tests/assertion"
)

const (
	Space     = "space-1"
	SpaceRoot = "/work"
	RepoPath  = "/work/app"
	RepoKey   = "repo:/work/app"
)

func (w *World) Repo(
	t assertion.Reporter,
	name string,
) {
	t.Helper()
	raw := fmt.Sprintf(`{"path":%q,"name":%q}`, RepoPath, name)
	if _, err := w.Service().Actions()[repoimport.ActionAddRepo](invocation.Call{SpaceID: Space}, raw); err != nil {
		t.Fatalf("add: %v", err)
	}
}

func (w *World) Invoke(
	t assertion.Reporter,
	id string,
	call invocation.Call,
	values string,
) error {
	t.Helper()
	route, found := w.Service().Actions()[id]
	if !found {
		t.Fatalf("no route %q", id)
	}
	call.SpaceID = Space
	_, err := route(call, values)
	return err
}

func RequireGuestKind(
	t assertion.Reporter,
	err error,
	kind problem.ErrorKind,
) {
	t.Helper()
	if err == nil || problem.AsError(err).Kind != kind {
		t.Fatalf("err = %v, want kind %q", err, kind)
	}
}
