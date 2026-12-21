package spawnrun_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnstep"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/preparefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/processfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/spawnrunfix"
)

func TestSpawnRunnerStartLaunchesATerminalRunner(t *testing.T) {
	h := spawnrunfix.NewSpawnHarness(t)
	runnerID, err := h.Runner.Start(context.Background(), "t1", "codex")
	require.NoError(t, err)
	require.NotEmpty(t, runnerID)
	require.Len(t, h.Terminal.Created, 1)
	require.Contains(t, h.Store.Kinds(), ledger.KindRunnerStarted)
	view, ok := h.Live.View("t1")
	require.True(t, ok)
	require.True(t, view.Started)
	require.Equal(t, "term-1", view.Runner.TerminalSession)
	require.Equal(t, int32(1), h.Wake.Woken.Load())
	require.Len(t, h.Records.Applied, 1)
}

func TestSpawnRunnerStartFailures(t *testing.T) {
	tests := []struct {
		name      string
		Providers *preparefix.FakeProviders
		Terminal  *processfix.FakeTerminal
	}{
		{name: "provider disabled", Providers: &preparefix.FakeProviders{RequireErr: errors.New("off")}, Terminal: &processfix.FakeTerminal{}},
		{name: "terminal cannot create the command", Providers: &preparefix.FakeProviders{}, Terminal: &processfix.FakeTerminal{CreateErr: errors.New("x")}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := spawnrunfix.NewSpawnHarness(t)
			h.Providers, h.Terminal = tc.Providers, tc.Terminal
			h.Wire(t)
			_, err := h.Runner.Start(context.Background(), "t1", "codex")
			require.Error(t, err)
			_, live := h.Live.View("t1")
			require.False(t, live)
		})
	}
}

func TestSpawnRunnerStartUnknownThread(t *testing.T) {
	h := spawnrunfix.NewSpawnHarness(t)
	_, err := h.Runner.Start(context.Background(), "nope", "codex")
	require.Error(t, err)
}

func TestSpawnRunnerOpenSkipsThreadsWithoutATerminalSurface(t *testing.T) {
	h := spawnrunfix.NewSpawnHarness(t)
	runnerID, err := h.Runner.Open(context.Background(), "t1", "codex")
	require.NoError(t, err)
	require.Empty(t, runnerID)
	require.Empty(t, h.Terminal.Created)
}

func TestSpawnRunnerSpawnUsesThePreallocatedRunnerID(t *testing.T) {
	h := spawnrunfix.NewSpawnHarness(t)
	got, err := h.Runner.Spawn(context.Background(), "t1", "codex", spawnstep.SpawnInput{
		RunnerID: "r-fixed", Selection: &selection.Selection{Model: "gpt", Effort: "high"},
	})
	require.NoError(t, err)
	require.Equal(t, "r-fixed", got)
}
