package decoration_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	decoration "github.com/char2cs/crowbar/extensions/git/internal/host/decorations"
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
)

func TestActionsSetThenGetRoundTripsTheStates(t *testing.T) {
	source := fake.NewDecorations(fake.NewFaults())
	actions := decoration.NewActions(tableOf(source))
	states := []lock.ActionState{{ID: "git.lock", Enabled: true}, {ID: "git.unlock"}}
	requireEqual(t, actions.Set("f1", states), nil)
	requireEqual(t, actions.Get("f1"), states)
	requireEqual(t, source.Get(fake.Target{Kind: fake.TargetFolder, ID: "f1"}, "row.actions"), []fake.Decoration{
		{Actions: []fake.ActionState{{ID: "git.lock", Enabled: true}, {ID: "git.unlock"}}},
	})
}

func TestActionsGetIsEmptyBeforeAnyPush(t *testing.T) {
	actions := decoration.NewActions(tableOf(fake.NewDecorations(fake.NewFaults())))
	requireEqual(t, len(actions.Get("f1")), 0)
}
