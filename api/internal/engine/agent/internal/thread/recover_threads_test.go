package thread_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

func TestThreadsRecover_FailsPendingThreadsWithAnOpenCreateKeepingThePrompt(t *testing.T) {
	w := newWorld(t)
	w.pending(t, "open")
	w.pending(t, "no-operation")
	w.pending(t, "started")
	_, err := w.threads.Start(t.Context(), "started")
	require.NoError(t, err)
	*w.operations = fakeOperations{"open", "started", "never-minted"}

	require.NoError(t, w.threads.Recover(t.Context()))

	failed, err := w.threads.Get(t.Context(), "open")
	require.NoError(t, err)
	assert.Equal(t, thread.StateFailed, failed.State)
	assert.Equal(t, thread.RestartReason, failed.Reason)
	assert.Equal(t, "hello", failed.Prompt)
	untouched, err := w.threads.Get(t.Context(), "no-operation")
	require.NoError(t, err)
	assert.Equal(t, thread.StatePending, untouched.State)
	ready, err := w.threads.Get(t.Context(), "started")
	require.NoError(t, err)
	assert.Equal(t, thread.StateReady, ready.State)
}

func TestThreadsRecover_NeverMintsAMissingThread(t *testing.T) {
	w := newWorld(t)
	*w.operations = fakeOperations{"never-minted"}

	require.NoError(t, w.threads.Recover(t.Context()))

	_, err := w.threads.Get(t.Context(), "never-minted")
	require.ErrorIs(t, err, thread.ErrNotFound)
}

func TestThreadsRecover_ARepeatChangesNothing(t *testing.T) {
	w := newWorld(t)
	w.pending(t, threadID)
	*w.operations = fakeOperations{threadID}
	require.NoError(t, w.threads.Recover(t.Context()))
	facts := w.h.factCount(t)

	require.NoError(t, w.threads.Recover(t.Context()))

	assert.Equal(t, facts, w.h.factCount(t))
}
