package spawnrun_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/spawnrun"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/flow"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/step"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"

	"github.com/stretchr/testify/require"
)

func TestSpawnRunnerStartLaunchesATerminalRunner(t *testing.T) {
	h := spawnrun.NewSpawnHarness(t)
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
		Providers *spawnrun.FakeProviders
		Terminal  *spawnrun.FakeTerminal
	}{
		{name: "provider disabled", Providers: &spawnrun.FakeProviders{RequireErr: errors.New("off")}, Terminal: &spawnrun.FakeTerminal{}},
		{name: "terminal cannot create the command", Providers: &spawnrun.FakeProviders{}, Terminal: &spawnrun.FakeTerminal{CreateErr: errors.New("x")}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := spawnrun.NewSpawnHarness(t)
			h.Providers, h.Terminal = tc.Providers, tc.Terminal
			h.Wire(t)
			_, err := h.Runner.Start(context.Background(), "t1", "codex")
			require.Error(t, err)
			_, live := h.Live.View("t1")
			require.False(t, live)
		})
	}
}

func TestSpawnRunnerSpawn_OnlyAFailureBeforeTheLaunchIsKnownNotToHaveStarted(t *testing.T) {
	boom := errors.New("boom")
	tests := []struct {
		name           string
		prepare        error
		assemble       error
		launch         error
		wantNotStarted bool
	}{
		{name: "preparing fails", prepare: boom, wantNotStarted: true},
		{name: "assembling fails", assemble: boom, wantNotStarted: true},
		{name: "launching fails", launch: boom},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var recorded error
			runner := spawnrun.NewRunner(spawnrun.Deps{
				Prepare: func(context.Context, string, string, string, step.Input) (flow.Prepared, error) {
					return flow.Prepared{}, tc.prepare
				},
				Assemble: func(context.Context, flow.Prepared) (flow.Assembled, error) {
					return flow.Assembled{}, tc.assemble
				},
				Launch: func(context.Context, flow.Prepared, flow.Assembled) (string, error) {
					return "", tc.launch
				},
				Failure: func(_ context.Context, _ string, _ string, err error) { recorded = err },
			})

			_, err := runner.Spawn(context.Background(), "t1", "codex", step.Input{})

			var notStarted *flow.NotStarted
			require.Equal(t, tc.wantNotStarted, errors.As(err, &notStarted))
			require.ErrorContains(t, err, "boom")
			require.Equal(t, err, recorded)
		})
	}
}

func TestSpawnRunnerStartUnknownThread(t *testing.T) {
	h := spawnrun.NewSpawnHarness(t)
	_, err := h.Runner.Start(context.Background(), "nope", "codex")
	require.Error(t, err)
}

func TestSpawnRunnerOpenSkipsThreadsWithoutATerminalSurface(t *testing.T) {
	h := spawnrun.NewSpawnHarness(t)
	runnerID, err := h.Runner.Open(context.Background(), "t1", "codex")
	require.NoError(t, err)
	require.Empty(t, runnerID)
	require.Empty(t, h.Terminal.Created)
}

func TestSpawnRunnerSpawnUsesThePreallocatedRunnerID(t *testing.T) {
	h := spawnrun.NewSpawnHarness(t)
	got, err := h.Runner.Spawn(context.Background(), "t1", "codex", step.Input{
		RunnerID: "r-fixed", Selection: &selection.Selection{Model: "gpt", Effort: "high"},
	})
	require.NoError(t, err)
	require.Equal(t, "r-fixed", got)
}
