package integrate_test

import (
	"sort"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

func invoke(
	t *testing.T,
	w *world,
	id string,
	call guest.Call,
	values string,
) (
	result guest.ActionResult,
	err error,
) {
	routes, _ := w.service().Actions()
	route, found := routes[id]
	if !found {
		t.Fatalf("no route %q", id)
	}
	call.SpaceID = space
	return route(call, values)
}

func guestKind(err error) guest.ErrorKind {
	return guest.AsError(err).Kind
}

func requireKind(
	t *testing.T,
	err error,
	kind guest.ErrorKind,
) {
	t.Helper()
	if err == nil || guestKind(err) != kind {
		t.Fatalf("err = %v, want kind %q", err, kind)
	}
}

func TestActionsExposeTheirIds(t *testing.T) {
	routes, retry := newWorld().service().Actions()
	ids := make([]string, 0, len(routes))
	for id := range routes {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	want := []string{"git.commit", "git.merge", "git.reparent", "git.set-merge-strategy"}
	if len(ids) != len(want) {
		t.Fatalf("ids = %v, want %v", ids, want)
	}
	for index := range want {
		if ids[index] != want[index] {
			t.Fatalf("ids = %v, want %v", ids, want)
		}
	}
	if retry == nil {
		t.Fatal("retry is nil")
	}
}
