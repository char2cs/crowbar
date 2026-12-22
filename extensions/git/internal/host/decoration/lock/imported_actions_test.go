package lock_test

import (
	"reflect"
	"testing"

	domaindecoration "github.com/char2cs/crowbar/extensions/git/internal/fake/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	decorationfake "github.com/char2cs/crowbar/extensions/git/internal/fake/host/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/view"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/lock"
	action "github.com/char2cs/crowbar/extensions/git/internal/lock/action"
)

func TestActionsSetThenGetRoundTripsTheStates(t *testing.T) {
	source := domaindecoration.NewDecorations(fault.NewFaults())
	actions := lock.NewActions(decorationfake.TableOf(source))
	states := []action.State{{ID: "git.lock", Enabled: true}, {ID: "git.unlock"}}
	requireEqual(t, actions.Set("f1", states), nil)
	requireEqual(t, actions.Get("f1"), states)
	requireEqual(t, source.Get(view.Target{Kind: view.TargetFolder, ID: "f1"}, "row.actions"), []domaindecoration.Decoration{
		{Actions: []domaindecoration.ActionState{{ID: "git.lock", Enabled: true}, {ID: "git.unlock"}}},
	})
}

func TestActionsGetIsEmptyBeforeAnyPush(t *testing.T) {
	actions := lock.NewActions(decorationfake.TableOf(domaindecoration.NewDecorations(fault.NewFaults())))
	requireEqual(t, len(actions.Get("f1")), 0)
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

func TestNewActionsStoresTheStatesOnTheSurface(t *testing.T) {
	actions := lock.NewActions(decorationfake.TableOf(domaindecoration.NewDecorations(fault.NewFaults())))
	states := []action.State{{ID: "git.lock", Enabled: true}}
	requireEqual(t, actions.Set("f1", states), nil)
	requireEqual(t, actions.Get("f1"), states)
}
