package orphan_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/swap/orphan"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/stretchr/testify/require"
)

type switchOrphansCase struct {
	name        string
	promptOwner string
	launching   string
	wantPending int
}

func (c switchOrphansCase) run(
	t *testing.T,
) {
	t.Helper()
	live := orphan.LiveWith(t, []model.Runner{{ID: "r1", CurrentChatID: "t1"}})
	defer live.BeginLaunch(c.launching)()
	store := orphan.StoreWith(t, orphan.PendingPromptRows(t, c.promptOwner))
	st, err := orphan.NewSwitchOrphans(store, live).Settle(context.Background(), "t1")
	require.NoError(t, err)
	require.Len(t, st.PendingPrompts(), c.wantPending)
}

func TestSwitchOrphansSettle(t *testing.T) {
	tests := []switchOrphansCase{
		{name: "the live runner's prompt stays pending", promptOwner: "r1", wantPending: 1},
		{name: "a prompt of a runner that is gone is settled", promptOwner: "ghost"},
		{name: "a prompt of a runner still launching stays pending", promptOwner: "r2", launching: "r2", wantPending: 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.run(t)
		})
	}
}
