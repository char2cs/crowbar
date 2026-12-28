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
	first, second := seat.NewWaiter("a"), seat.NewWaiter("b")
	state := seat.State{Waiters: []*seat.Waiter{first, second}}

	require.True(t, state.Dequeue(second))
	require.False(t, state.Dequeue(second))
	require.Same(t, first, state.PopWaiter())
	require.Nil(t, state.PopWaiter())
}

func busyWith(
	kind string,
) *seat.Member {
	return &seat.Member{Busy: true, Kind: kind}
}

func TestState_AKindIsFullOnceItHoldsItsShareOfBusyMembers(t *testing.T) {
	tests := []struct {
		name    string
		members []*seat.Member
		want    bool
	}{
		{name: "nothing runs"},
		{name: "one runs", members: []*seat.Member{busyWith("diff"), busyWith("status")}},
		{name: "an idle member counts for nobody", members: []*seat.Member{busyWith("diff"), {Kind: "diff"}}},
		{name: "two run", members: []*seat.Member{busyWith("diff"), busyWith("diff")}, want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			state := seat.State{Members: tt.members}

			require.Equal(t, tt.want, state.Full("diff"))
		})
	}
}

func TestState_AWaiterOfAFullKindLetsOthersPass(t *testing.T) {
	blocked, free := seat.NewWaiter("diff"), seat.NewWaiter("status")
	state := seat.State{
		Members: []*seat.Member{busyWith("diff"), busyWith("diff")},
		Waiters: []*seat.Waiter{blocked, free},
	}

	require.Same(t, free, state.PopWaiter())
	require.Nil(t, state.PopWaiter())

	state.Members[0].Busy = false
	require.Same(t, blocked, state.PopWaiter())
}

func TestState_DrainReleasesTheWaitersOfAFullKindToo(t *testing.T) {
	waiter := seat.NewWaiter("diff")
	state := seat.State{Members: []*seat.Member{busyWith("diff"), busyWith("diff")}, Waiters: []*seat.Waiter{waiter}}

	require.Empty(t, state.Drain())

	require.Nil(t, <-waiter.Ready)
	require.Empty(t, state.Waiters)
}

func TestState_DrainClaimsIdleMembersAndReleasesWaiters(t *testing.T) {
	idle := &seat.Member{Parked: make(chan struct{})}
	busy := &seat.Member{Busy: true}
	waiter := seat.NewWaiter("a")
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
