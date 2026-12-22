package lock_test

import (
	"reflect"
	"testing"

	domaindecoration "github.com/char2cs/crowbar/extensions/git/internal/fake/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	decorationfake "github.com/char2cs/crowbar/extensions/git/internal/fake/host/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/pair"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/view"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/lock"
	"github.com/char2cs/crowbar/extensions/git/internal/rowaction"
)

func TestActionsSetStoresTheStatesAndParamsOnTheSurface(t *testing.T) {
	source := domaindecoration.NewDecorations(fault.NewFaults())
	actions := lock.NewActions(decorationfake.TableOf(source))
	params := map[string]string{"checkout": "/work/app", "branch": "feat"}
	states := []rowaction.State{{ID: "git.lock", Enabled: true}, {ID: "git.detach", Params: params}}
	requireEqual(t, actions.Set("f1", states), nil)
	requireEqual(t, source.Get(view.Target{Kind: view.TargetFolder, ID: "f1"}, "row.actions"), []domaindecoration.Decoration{
		{Actions: []domaindecoration.ActionState{
			{ID: "git.lock", Enabled: true},
			{ID: "git.detach", Params: []pair.Pair{{Key: "branch", Value: "feat"}, {Key: "checkout", Value: "/work/app"}}},
		}},
	})
}

func requireEqual[T any](
	t *testing.T,
	got T,
	want T,
) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}
