package seat_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool/internal/seat"
)

func TestState_IdleSkipsBusyMembers(t *testing.T) {
	busy := &seat.Member{Busy: true}
	idle := &seat.Member{}
	tests := []struct {
		name    string
		members []*seat.Member
		want    *seat.Member
	}{
		{name: "no members"},
		{name: "only busy", members: []*seat.Member{busy}},
		{name: "first idle", members: []*seat.Member{busy, idle}, want: idle},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			state := seat.State{Members: tt.members}

			require.Same(t, tt.want, state.Idle())
		})
	}
}

func TestState_WaitersAreServedInOrder(t *testing.T) {
	first, second := seat.NewWaiter(), seat.NewWaiter()
	state := seat.State{Waiters: []*seat.Waiter{first, second}}

	require.True(t, state.Dequeue(second))
	require.False(t, state.Dequeue(second))
	require.Same(t, first, state.PopWaiter())
	require.Nil(t, state.PopWaiter())
}

func TestState_DrainClaimsIdleMembersAndReleasesWaiters(t *testing.T) {
	idle := &seat.Member{Parked: make(chan struct{})}
	busy := &seat.Member{Busy: true}
	waiter := seat.NewWaiter()
	state := seat.State{Members: []*seat.Member{idle, busy}, Waiters: []*seat.Waiter{waiter}}

	claimed := state.Drain()

	require.Equal(t, []*seat.Member{idle}, claimed)
	require.True(t, idle.Busy)
	require.Nil(t, <-waiter.Ready)
	require.Empty(t, state.Members)
}

func TestState_AddToCountsLiveInstances(t *testing.T) {
	state := seat.State{Members: []*seat.Member{{}, {}}}

	require.Equal(t, model.Stats{}, state.AddTo(model.Stats{}))
}

func TestState_RemoveDropsOneMember(t *testing.T) {
	keep, drop := &seat.Member{}, &seat.Member{}
	state := seat.State{Members: []*seat.Member{keep, drop}}

	state.Remove(drop)

	require.Equal(t, []*seat.Member{keep}, state.Members)
}
