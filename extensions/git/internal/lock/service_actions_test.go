package lock_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/fixture/rootfix"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/keeper"
)

func TestActionsExposeTheirIds(t *testing.T) {
	routes := rootfix.NewRig(t).Service.Actions()
	ids := make([]string, 0, len(routes))
	for id := range routes {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	want := []string{keeper.ActionLock, keeper.ActionUnlock}
	if !slices.Equal(ids, want) {
		t.Fatalf("ids = %v, want %v", ids, want)
	}
}
