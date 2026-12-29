package swaplaunch_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/step"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/halt/settle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/prepare"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/swap"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/swap/displace"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/swap/orphan"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/swaplaunch"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/swaplaunch/handoff"
)

type fakeSwitchSpawner struct {
	inputs []step.Input
	Err    error
}

func (s *fakeSwitchSpawner) Spawn(
	_ context.Context,
	_ string,
	providerID string,
	in step.Input,
) (
	string,
	error,
) {
	s.inputs = append(s.inputs, in)
	if s.Err != nil {
		return "", s.Err
	}
	return "runner-for-" + providerID, nil
}

type fakeConversations struct{}

func (fakeConversations) Whole(
	_ context.Context,
	_ string,
) (
	string,
	error,
) {
	return "handoff", nil
}

func (fakeConversations) Since(
	_ context.Context,
	_ string,
	_ time.Time,
) (
	string,
	error,
) {
	return "handoff", nil
}

func (fakeConversations) Turns(
	_ context.Context,
	_ string,
) (
	[]ledger.Turn,
	error,
) {
	return nil, nil
}

type switchLaunchCase struct {
	name       string
	runners    []model.Runner
	Rows       []ledger.Row
	Providers  swaplaunch.FakeProviders
	resolver   swaplaunch.FakeCapabilityDescriptors
	spawnErr   error
	want       string
	wantErr    string
	wantSpawns int
	wantQuit   []string
}

func (c switchLaunchCase) run(
	t *testing.T,
) {
	t.Helper()
	live := swaplaunch.LiveWith(t, c.runners)
	store := swaplaunch.StoreWith(t, c.Rows)
	ender := &swaplaunch.FakeSwitchEnder{Live: live}
	spawner := &fakeSwitchSpawner{Err: c.spawnErr}
	orphans := orphan.NewOrphan(store, live)
	gate := swap.NewGate(
		swap.NewSettled(live), settle.NewStale(store, live).Settle, store,
		orphan.NewPending(orphans, &swaplaunch.FakeLedgerWatcher{Store: store}).WaitOut,
	)
	launch := swaplaunch.NewLaunch(swaplaunch.Deps{
		Providers:   c.Providers,
		Descriptors: c.resolver,
		Store:       store,
		Clear:       gate.Clear,
		HandoffOf:   handoff.NewHandoff(&fakeConversations{}).Of,
		Displace:    displace.NewDisplace(live, orphans.Settle, owesNothing, ender).Displace,
		Start:       spawner.Spawn,
		PlanLaunch:  prepare.PlanLaunch,
	})
	hold, park := swaplaunch.NewHold(t)
	got, err := launch.SwitchLocked(park, hold, "t1", "codex")
	swaplaunch.RequireFailure(t, err, c.wantErr)
	require.Equal(t, c.want, got)
	require.Len(t, spawner.inputs, c.wantSpawns)
	require.Equal(t, c.wantQuit, ender.Quit)
	requireFreshLaunch(t, spawner.inputs)
}

func owesNothing(
	context.Context,
	string,
	ledger.State,
) bool {
	return false
}

func requireFreshLaunch(
	t *testing.T,
	inputs []step.Input,
) {
	t.Helper()
	for _, in := range inputs {
		require.NotNil(t, in.Launch)
		require.False(t, in.Resuming)
	}
}

func TestSwitchLaunchSwitchLocked(t *testing.T) {
	d := swaplaunch.FakeCapabilityDescriptors{D: swaplaunch.ShippedDescriptor(t, "codex")}
	runner := []model.Runner{{ID: "r1", CurrentChatID: "t1"}}
	tests := []switchLaunchCase{
		{name: "fresh switch spawns the target", resolver: d, want: "runner-for-codex", wantSpawns: 1},
		{name: "provider disabled", Providers: swaplaunch.FakeProviders{RequireErr: errors.New("disabled")}, resolver: d, wantErr: "disabled"},
		{name: "descriptor unresolvable", resolver: swaplaunch.FakeCapabilityDescriptors{Err: errors.New("gone")}, wantErr: "resolve descriptor"},
		{name: "work in progress refuses", runners: runner, Rows: swaplaunch.RunningTurnRows(t, "r1"), resolver: d, wantErr: record.ErrBusy.Error()},
		{name: "spawn fails", resolver: d, spawnErr: errors.New("exec"), wantErr: "exec", wantSpawns: 1},
		{
			name: "outgoing CLI is quit then the switch goes around again", runners: runner, resolver: d,
			want: "runner-for-codex", wantSpawns: 1, wantQuit: []string{"t1"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.run(t)
		})
	}
}
