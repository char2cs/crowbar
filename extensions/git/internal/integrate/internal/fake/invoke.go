package fake

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
)

func Invoke(
	t Reporter,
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
