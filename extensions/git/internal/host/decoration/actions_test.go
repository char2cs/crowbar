package decoration_test

import (
	"reflect"
	"testing"

	action "github.com/char2cs/crowbar/extensions/git/internal/lock/action"

	domaindecoration "github.com/char2cs/crowbar/extensions/git/internal/fake/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	decorationfake "github.com/char2cs/crowbar/extensions/git/internal/fake/host/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration"
)

func TestNewActionsStoresTheStatesOnTheSurface(t *testing.T) {
	actions := decoration.NewActions(decorationfake.TableOf(domaindecoration.NewDecorations(fault.NewFaults())))
	states := []action.State{{ID: "git.lock", Enabled: true}}
	requireEqual(t, actions.Set("f1", states), nil)
	requireEqual(t, actions.Get("f1"), states)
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
