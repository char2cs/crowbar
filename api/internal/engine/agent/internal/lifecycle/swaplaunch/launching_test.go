package swaplaunch_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnstep"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/halt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/capabilityfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/haltfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/preparefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/resumefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/surfacefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/swapfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/swap"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/swaplaunch"
)

type fakeSwitchSpawner struct {
	inputs []spawnstep.SpawnInput
	Err    error
}

func (s *fakeSwitchSpawner) Spawn(
	_ context.Context,
	_ string,
	providerID string,
	in spawnstep.SpawnInput,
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

type switchLaunchCase struct {
	name       string
	runners    []model.Runner
	Rows       []ledger.Row
	Providers  preparefix.FakeProviders
	resolver   capabilityfix.FakeCapabilityDescriptors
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
	live := resumefix.LiveWith(t, c.runners)
	store := haltfix.StoreWith(t, c.Rows)
	ender := &swapfix.FakeSwitchEnder{Live: live}
	spawner := &fakeSwitchSpawner{Err: c.spawnErr}
	orphans := swap.NewSwitchOrphans(store, live)
	gate := swap.NewSwitchGate(
		swap.NewSwitchSettled(live), halt.NewStopStale(store, live), store,
		swap.NewSwitchPending(orphans, &swapfix.FakeLedgerWatcher{Store: store}),
	)
	launch := swaplaunch.NewSwitchLaunch(
		c.Providers, c.resolver, store, gate, swaplaunch.NewSwitchHandoff(&fakeConversations{}),
		swap.NewSwitchDisplace(live, orphans, ender), spawner,
	)
	hold, park := swapfix.NewHold(t)
	got, err := launch.SwitchLocked(park, hold, "t1", "codex")
	capabilityfix.RequireFailure(t, err, c.wantErr)
	require.Equal(t, c.want, got)
	require.Len(t, spawner.inputs, c.wantSpawns)
	require.Equal(t, c.wantQuit, ender.Quit)
	requireFreshLaunch(t, spawner.inputs)
}

func requireFreshLaunch(
	t *testing.T,
	inputs []spawnstep.SpawnInput,
) {
	t.Helper()
	for _, in := range inputs {
		require.NotNil(t, in.Launch)
		require.False(t, in.Resuming)
	}
}

func TestSwitchLaunchSwitchLocked(t *testing.T) {
	d := capabilityfix.FakeCapabilityDescriptors{D: surfacefix.ShippedDescriptor(t, "codex")}
	runner := []model.Runner{{ID: "r1", CurrentChatID: "t1"}}
	tests := []switchLaunchCase{
		{name: "fresh switch spawns the target", resolver: d, want: "runner-for-codex", wantSpawns: 1},
		{name: "provider disabled", Providers: preparefix.FakeProviders{RequireErr: errors.New("disabled")}, resolver: d, wantErr: "disabled"},
		{name: "descriptor unresolvable", resolver: capabilityfix.FakeCapabilityDescriptors{Err: errors.New("gone")}, wantErr: "resolve descriptor"},
		{name: "work in progress refuses", runners: runner, Rows: haltfix.RunningTurnRows(t, "r1"), resolver: d, wantErr: record.ErrBusy.Error()},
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
