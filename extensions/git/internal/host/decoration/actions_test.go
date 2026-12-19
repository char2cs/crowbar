package decoration_test

import (
	"testing"

	domaindecoration "github.com/char2cs/crowbar/extensions/git/internal/fake/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/view"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/internal/fixture/rootfix"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/action"
)

func TestActionsSetThenGetRoundTripsTheStates(t *testing.T) {
	source := domaindecoration.NewDecorations(fault.NewFaults())
	actions := decoration.NewActions(rootfix.TableOf(source))
	states := []action.State{{ID: "git.lock", Enabled: true}, {ID: "git.unlock"}}
	rootfix.RequireEqual(t, actions.Set("f1", states), nil)
	rootfix.RequireEqual(t, actions.Get("f1"), states)
	rootfix.RequireEqual(t, source.Get(view.Target{Kind: view.TargetFolder, ID: "f1"}, "row.actions"), []domaindecoration.Decoration{
		{Actions: []domaindecoration.ActionState{{ID: "git.lock", Enabled: true}, {ID: "git.unlock"}}},
	})
}

func TestActionsGetIsEmptyBeforeAnyPush(t *testing.T) {
	actions := decoration.NewActions(rootfix.TableOf(domaindecoration.NewDecorations(fault.NewFaults())))
	rootfix.RequireEqual(t, len(actions.Get("f1")), 0)
}
