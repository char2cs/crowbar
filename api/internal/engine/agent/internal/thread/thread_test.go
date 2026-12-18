package thread_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/fault"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/internal/fixture"
	threadstate "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/state"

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

	assert.Equal(t, threadstate.Ready, idle)
	assert.Equal(t, threadstate.Running, busy)
}

func TestThreads_GetAndStateOfAMissingThread(t *testing.T) {
	w := fixture.NewWorld(t)

	_, getErr := w.Threads.Get(t.Context(), "missing")
	_, stateErr := w.Threads.State(t.Context(), "missing")

	require.ErrorIs(t, getErr, fault.ErrNotFound)
	require.ErrorIs(t, stateErr, fault.ErrNotFound)
}
