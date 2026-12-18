package lifecycle_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/hold"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/phase"
)

type fakeSwitchSurface struct {
	moved []string
	err   error
}

func (s *fakeSwitchSurface) Move(
	_ context.Context,
	threadID string,
	surface string,
) error {
	s.moved = append(s.moved, threadID+"/"+surface)
	return s.err
}

type switchProviderCase struct {
	name       string
	surface    string
	moveErr    error
	wantMoved  []string
	wantCalls  []string
	wantRunner string
	wantErr    string
}

func (c switchProviderCase) run(
	t *testing.T,
) {
	t.Helper()
	surfaces := &fakeSwitchSurface{err: c.moveErr}
	locked := &fakeSwitcher{runnerID: "r9"}
	switcher := lifecycle.NewSwitchProvider(
		hold.NewHolds(hold.NewLocks(), hold.NewParks()),
		phase.NewPhases(fakeSnapshots{}), liveWith(t, []session.Runner{}), surfaces, locked,
	)
	got, err := switcher.Switch(context.Background(), "t1", "codex", c.surface)
	requireFailure(t, err, c.wantErr)
	require.Equal(t, c.wantRunner, got)
	require.Equal(t, c.wantMoved, surfaces.moved)
	require.Equal(t, c.wantCalls, locked.calls)
}

func TestSwitchProviderSwitch(t *testing.T) {
	tests := []switchProviderCase{
		{name: "switches under the hold", wantCalls: []string{"t1/codex"}, wantRunner: "r9"},
		{name: "records the surface first", surface: "terminal", wantMoved: []string{"t1/terminal"}, wantCalls: []string{"t1/codex"}, wantRunner: "r9"},
		{name: "surface refused ends the switch", surface: "terminal", moveErr: errors.New("db"), wantMoved: []string{"t1/terminal"}, wantErr: "db"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.run(t)
		})
	}
}
