package provider_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/swaplaunch/provider"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/exclusion"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/progress"

	"github.com/stretchr/testify/require"
)

type fakeSwitchSurface struct {
	moved []string
	Err   error
}

func (s *fakeSwitchSurface) Move(
	_ context.Context,
	threadID string,
	surface string,
) error {
	s.moved = append(s.moved, threadID+"/"+surface)
	return s.Err
}

type switchProviderCase struct {
	name       string
	surface    string
	moveErr    error
	state      string
	wantMoved  []string
	wantCalls  []string
	wantRunner string
	wantErr    string
}

func (c switchProviderCase) run(
	t *testing.T,
) {
	t.Helper()
	surfaces := &fakeSwitchSurface{Err: c.moveErr}
	locked := &provider.FakeSwitcher{RunnerID: "r9"}
	switcher := provider.NewProvider(
		lease.NewHolds(exclusion.NewLocks(), exclusion.NewParks()),
		progress.NewPhases(provider.FakeSnapshots{}), provider.LiveWith(t, []model.Runner{}), surfaces.Move, locked.SwitchLocked,
		func(
			_ context.Context,
			id string,
		) (
			record.Record,
			error,
		) {
			return record.Record{ID: id, State: c.state}, nil
		},
	)
	got, err := switcher.Switch(context.Background(), "t1", "codex", c.surface)
	provider.RequireFailure(t, err, c.wantErr)
	require.Equal(t, c.wantRunner, got)
	require.Equal(t, c.wantMoved, surfaces.moved)
	require.Equal(t, c.wantCalls, locked.Calls)
}

func TestSwitchProviderSwitch(t *testing.T) {
	tests := []switchProviderCase{
		{name: "switches under the hold", wantCalls: []string{"t1/codex"}, wantRunner: "r9"},
		{name: "a failed thread waits for Retry", surface: "terminal", state: record.StateFailed, wantErr: "thread: failed"},
		{name: "records the surface first", surface: "terminal", wantMoved: []string{"t1/terminal"}, wantCalls: []string{"t1/codex"}, wantRunner: "r9"},
		{name: "surface refused ends the switch", surface: "terminal", moveErr: errors.New("db"), wantMoved: []string{"t1/terminal"}, wantErr: "db"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.run(t)
		})
	}
}
