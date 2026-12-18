package rootfix

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

func Invoke(
	t *testing.T,
	w *World,
	id string,
	call invocation.Call,
	values string,
) (
	result answer.ActionResult,
	err error,
) {
	routes, _ := w.Service().Actions()
	route, found := routes[id]
	if !found {
		t.Fatalf("no route %q", id)
	}
	call.SpaceID = Space
	return route(call, values)
}

func guestKind(err error) problem.ErrorKind {
	return problem.AsError(err).Kind
}

func RequireKind(
	t *testing.T,
	err error,
	kind problem.ErrorKind,
) {
	t.Helper()
	if err == nil || guestKind(err) != kind {
		t.Fatalf("err = %v, want kind %q", err, kind)
	}
}
