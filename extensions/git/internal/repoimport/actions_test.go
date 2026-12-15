package repoimport_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

func (w *world) invoke(
	t *testing.T,
	id string,
	call guest.Call,
	values string,
) error {
	t.Helper()
	route, found := w.service().Actions()[id]
	if !found {
		t.Fatalf("no route %q", id)
	}
	call.SpaceID = space
	_, err := route(call, values)
	return err
}

func TestActionsExposeTheirIds(t *testing.T) {
	routes := newWorld().service().Actions()
	ids := make([]string, 0, len(routes))
	for id := range routes {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	want := []string{"git.add-repo", "git.change-icon", "git.rename"}
	if !slices.Equal(ids, want) {
		t.Fatalf("ids = %v, want %v", ids, want)
	}
}
