package lock_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
)

const (
	worktreeKey   = "repo:/work/app/wt:/work/app-wt"
	repoFolderKey = "repo:/work/app"
	branchFolder  = "repo:/work/app/branch:feature"
)

func invoke(
	t *testing.T,
	r *rig,
	id string,
	call guest.Call,
) error {
	t.Helper()
	route, found := r.service.Actions()[id]
	if !found {
		t.Fatalf("no route %q", id)
	}
	_, err := route(call, "")
	return err
}

func TestActionsExposeTheirIds(t *testing.T) {
	routes := newRig(t).service.Actions()
	ids := make([]string, 0, len(routes))
	for id := range routes {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	want := []string{lock.ActionLock, lock.ActionUnlock}
	if !slices.Equal(ids, want) {
		t.Fatalf("ids = %v, want %v", ids, want)
	}
}
