package attachment_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	"github.com/stretchr/testify/require"
)

func TestNativeDetachDetach(t *testing.T) {
	tests := []detachCase{
		{name: "returns to the api", wantReconnect: true, wantSurface: model.SurfaceChat},
		{name: "a turn runs", busy: true, wantErr: record.ErrBusy, wantSurface: model.SurfaceTerminal},
		{name: "runner is ending", ending: true, wantSurface: model.SurfaceTerminal},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			detachAndVerify(t, tc)
		})
	}
}

type detachCase struct {
	name          string
	busy          bool
	ending        bool
	wantErr       error
	wantReconnect bool
	wantSurface   string
}

func detachAndVerify(
	t *testing.T,
	tc detachCase,
) {
	t.Helper()
	w := newNativeWorld(t, []string{"codex"})
	require.NoError(t, w.view.Show(t.Context(), nativeThread))
	if tc.busy {
		w.running.Begin(nativeThread)
	}
	if tc.ending {
		_, marked := w.Live.MarkExiting(nativeRunner, model.AgentExitDisplaced)
		require.True(t, marked)
	}

	err := w.view.Hide(t.Context(), nativeThread)

	require.ErrorIs(t, err, tc.wantErr)
	require.Equal(t, tc.wantReconnect, len(w.transport.reconnected) == 1)
	require.Equal(t, tc.wantSurface, w.surfaces.Get(nativeRunner))
}

func TestNativeDetachEndsAProcesslessRunnerWhenTheAPICannotBeRestored(t *testing.T) {
	w := newNativeWorld(t, []string{"codex"})
	require.NoError(t, w.view.Show(t.Context(), nativeThread))

	require.NoError(t, w.view.Hide(t.Context(), nativeThread))

	require.Equal(t, []string{nativeRunner}, w.Exits.Reconciled)
}

func TestNativeDetachKeepsARunnerThatStillHasATerminal(t *testing.T) {
	w := newNativeWorld(t, []string{"codex"})
	_, updated := w.Live.Update(nativeRunner, func(runner *model.Runner) { runner.TerminalSession = "pty" })
	require.True(t, updated)
	require.NoError(t, w.view.Show(t.Context(), nativeThread))

	require.NoError(t, w.view.Hide(t.Context(), nativeThread))

	require.Empty(t, w.Exits.Reconciled)
}
