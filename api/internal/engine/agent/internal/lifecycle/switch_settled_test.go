package lifecycle_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/exit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	threadhold "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/hold"
)

func newHold(
	t *testing.T,
) (
	*threadhold.Hold,
	context.Context,
) {
	t.Helper()
	holds := threadhold.NewHolds(threadhold.NewLocks(), threadhold.NewParks())
	hold, park, err := holds.Acquire(context.Background(), "t1")
	require.NoError(t, err)
	t.Cleanup(hold.Release)
	return hold, park
}

type switchSettledCase struct {
	name    string
	runners []session.Runner
	exiting bool
}

func (c switchSettledCase) run(
	t *testing.T,
) {
	t.Helper()
	live := liveWith(t, c.runners)
	if c.exiting {
		_, ok := live.MarkExiting("r1", exit.Exited)
		require.True(t, ok)
		go live.Remove("r1")
	}
	hold, park := newHold(t)
	require.NoError(t, lifecycle.NewSwitchSettled(live).Wait(park, hold, "t1"))
	_, still := live.ByThread("t1")
	require.Equal(t, len(c.runners) > 0 && !c.exiting, still)
}

func TestSwitchSettledWait(t *testing.T) {
	runner := session.Runner{ID: "r1", CurrentChatID: "t1"}
	tests := []switchSettledCase{
		{name: "no runner"},
		{name: "runner not ending", runners: []session.Runner{runner}},
		{name: "runner ending is waited out", runners: []session.Runner{runner}, exiting: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.run(t)
		})
	}
}

func TestSwitchSettledWaitStopsWhenPreempted(t *testing.T) {
	live := liveWith(t, []session.Runner{{ID: "r1", CurrentChatID: "t1"}})
	_, ok := live.MarkExiting("r1", exit.Exited)
	require.True(t, ok)
	hold, _ := newHold(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	require.ErrorIs(t, lifecycle.NewSwitchSettled(live).Wait(ctx, hold, "t1"), context.Canceled)
}
