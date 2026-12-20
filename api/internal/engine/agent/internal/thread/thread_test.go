package thread_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/internal/fixture"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestThreads_StateIsRunningWhileATurnIsInProgress(t *testing.T) {
	w := fixture.NewWorld(t)
	w.Pending(t, fixture.ThreadID)
	_, err := w.Threads.Start(t.Context(), fixture.ThreadID)
	require.NoError(t, err)

	idle, err := w.Threads.State(t.Context(), fixture.ThreadID)
	require.NoError(t, err)
	w.Running.Begin(fixture.ThreadID)
	busy, err := w.Threads.State(t.Context(), fixture.ThreadID)
	require.NoError(t, err)

	assert.Equal(t, record.StateReady, idle)
	assert.Equal(t, record.StateRunning, busy)
}

func TestThreads_GetAndStateOfAMissingThread(t *testing.T) {
	w := fixture.NewWorld(t)

	_, getErr := w.Threads.Get(t.Context(), "missing")
	_, stateErr := w.Threads.State(t.Context(), "missing")

	require.ErrorIs(t, getErr, record.ErrNotFound)
	require.ErrorIs(t, stateErr, record.ErrNotFound)
}
