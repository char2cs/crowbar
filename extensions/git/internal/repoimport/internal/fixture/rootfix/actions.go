package rootfix

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
)

func (w *World) Invoke(
	t *testing.T,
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
