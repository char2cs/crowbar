package lifecycle_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/fault"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

type fakeSwitchSpawner struct {
	inputs []lifecycle.SpawnInput
	err    error
}

func (s *fakeSwitchSpawner) Spawn(
	_ context.Context,
	_ string,
	providerID string,
	in lifecycle.SpawnInput,
) (
	string,
	error,
) {
	s.inputs = append(s.inputs, in)
	if s.err != nil {
		return "", s.err
	}
	return "runner-for-" + providerID, nil
}

type switchLaunchCase struct {
	name       string
	runners    []session.Runner
	rows       []transcript.AliasLedgerRow
	providers  fakeProviders
	resolver   fakeCapabilityDescriptors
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
	live := liveWith(t, c.runners)
	store := storeWith(t, c.rows)
	ender := &fakeSwitchEnder{live: live}
	spawner := &fakeSwitchSpawner{err: c.spawnErr}
	orphans := lifecycle.NewSwitchOrphans(store, live)
	gate := lifecycle.NewSwitchGate(
		lifecycle.NewSwitchSettled(live), lifecycle.NewStopStale(store, live), store,
		lifecycle.NewSwitchPending(orphans, &fakeLedgerWatcher{store: store}),
	)
	launch := lifecycle.NewSwitchLaunch(
		c.providers, c.resolver, store, gate, lifecycle.NewSwitchHandoff(&fakeConversations{}),
		lifecycle.NewSwitchDisplace(live, orphans, ender), spawner,
	)
	hold, park := newHold(t)
	got, err := launch.SwitchLocked(park, hold, "t1", "codex")
	requireFailure(t, err, c.wantErr)
	require.Equal(t, c.want, got)
	require.Len(t, spawner.inputs, c.wantSpawns)
	require.Equal(t, c.wantQuit, ender.quit)
	requireFreshLaunch(t, spawner.inputs)
}

func requireFreshLaunch(
	t *testing.T,
	inputs []lifecycle.SpawnInput,
) {
	t.Helper()
	for _, in := range inputs {
		require.NotNil(t, in.Launch)
		require.False(t, in.Resuming)
	}
}

func TestSwitchLaunchSwitchLocked(t *testing.T) {
	d := fakeCapabilityDescriptors{d: shippedDescriptor(t, "codex")}
	runner := []session.Runner{{ID: "r1", CurrentChatID: "t1"}}
	tests := []switchLaunchCase{
		{name: "fresh switch spawns the target", resolver: d, want: "runner-for-codex", wantSpawns: 1},
		{name: "provider disabled", providers: fakeProviders{requireErr: errors.New("disabled")}, resolver: d, wantErr: "disabled"},
		{name: "descriptor unresolvable", resolver: fakeCapabilityDescriptors{err: errors.New("gone")}, wantErr: "resolve descriptor"},
		{name: "work in progress refuses", runners: runner, rows: runningTurnRows(t, "r1"), resolver: d, wantErr: fault.ErrBusy.Error()},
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
