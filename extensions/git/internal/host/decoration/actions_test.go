package decoration_test

import (
	"testing"

	fakedecoration "github.com/char2cs/crowbar/extensions/git/internal/fake/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/view"
	decoration "github.com/char2cs/crowbar/extensions/git/internal/host/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
)

func TestActionsSetThenGetRoundTripsTheStates(t *testing.T) {
	source := fakedecoration.NewDecorations(fault.NewFaults())
	actions := decoration.NewActions(tableOf(source))
	states := []lock.ActionState{{ID: "git.lock", Enabled: true}, {ID: "git.unlock"}}
	requireEqual(t, actions.Set("f1", states), nil)
	requireEqual(t, actions.Get("f1"), states)
	requireEqual(t, source.Get(view.Target{Kind: view.TargetFolder, ID: "f1"}, "row.actions"), []fakedecoration.Decoration{
		{Actions: []fakedecoration.ActionState{{ID: "git.lock", Enabled: true}, {ID: "git.unlock"}}},
	})
}

func TestActionsGetIsEmptyBeforeAnyPush(t *testing.T) {
	actions := decoration.NewActions(tableOf(fakedecoration.NewDecorations(fault.NewFaults())))
	requireEqual(t, len(actions.Get("f1")), 0)
}
