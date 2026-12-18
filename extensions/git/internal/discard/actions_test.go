package discard_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/discard"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

func invoke(
	t *testing.T,
	w *world,
	id string,
	call invocation.Call,
	values string,
) (
	result answer.ActionResult,
	err error,
) {
	t.Helper()
	route, found := w.service().Actions()[id]
	if !found {
		t.Fatalf("no route %q", id)
	}
	call.SpaceID = space
	return route(call, values)
}

func requireKind(
	t *testing.T,
	err error,
	kind problem.ErrorKind,
) {
	t.Helper()
	if err == nil || problem.AsError(err).Kind != kind {
		t.Fatalf("err = %v, want kind %q", err, kind)
	}
}

func TestActionsExposeTheSixIds(t *testing.T) {
	routes := newWorld().service().Actions()
	ids := make([]string, 0, len(routes))
	for id := range routes {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	want := []string{
		discard.ActionDiscard,
		discard.ActionDiscardDone,
		discard.ActionFolderLabel,
		discard.ActionRemove,
		discard.ActionRemoveDone,
		discard.ActionWorkAtRisk,
	}
	slices.Sort(want)
	if !slices.Equal(ids, want) {
		t.Fatalf("ids = %v, want %v", ids, want)
	}
}
