package swap_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/resumefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/swapfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/swap"
)

type switchSettledCase struct {
	name    string
	runners []model.Runner
	exiting bool
}

func (c switchSettledCase) run(
	t *testing.T,
) {
	t.Helper()
	live := resumefix.LiveWith(t, c.runners)
	if c.exiting {
		_, ok := live.MarkExiting("r1", model.AgentExitExited)
		require.True(t, ok)
		go live.Remove("r1")
	}
	hold, park := swapfix.NewHold(t)
	require.NoError(t, swap.NewSwitchSettled(live).Wait(park, hold, "t1"))
	_, still := live.ByThread("t1")
	require.Equal(t, len(c.runners) > 0 && !c.exiting, still)
}

func TestSwitchSettledWait(t *testing.T) {
	runner := model.Runner{ID: "r1", CurrentChatID: "t1"}
	tests := []switchSettledCase{
		{name: "no runner"},
		{name: "runner not ending", runners: []model.Runner{runner}},
		{name: "runner ending is waited out", runners: []model.Runner{runner}, exiting: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.run(t)
		})
	}
}

func TestSwitchSettledWaitStopsWhenPreempted(t *testing.T) {
	live := resumefix.LiveWith(t, []model.Runner{{ID: "r1", CurrentChatID: "t1"}})
	_, ok := live.MarkExiting("r1", model.AgentExitExited)
	require.True(t, ok)
	hold, _ := swapfix.NewHold(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	require.ErrorIs(t, swap.NewSwitchSettled(live).Wait(ctx, hold, "t1"), context.Canceled)
}
