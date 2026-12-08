package thread_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

func TestThreadsRetry_ReturnsAFailedThreadToPendingThenItStarts(t *testing.T) {
	w := newWorld(t)
	w.pending(t, threadID)
	_, err := w.threads.Fail(t.Context(), threadID, "boom")
	require.NoError(t, err)

	pending, err := w.threads.Retry(t.Context(), threadID)
	require.NoError(t, err)
	started, startErr := w.threads.Start(t.Context(), threadID)

	assert.Equal(t, thread.StatePending, pending.State)
	assert.Empty(t, pending.Reason)
	assert.Equal(t, "hello", pending.Prompt)
	require.NoError(t, startErr)
	assert.Equal(t, thread.StateReady, started.State)
	assert.Equal(t, map[string]string{threadID: "hello"}, w.prompts.delivered)
}

func TestThreadsRetry_RefusesAThreadThatDidNotFail(t *testing.T) {
	w := newWorld(t)
	w.pending(t, threadID)

	_, err := w.threads.Retry(t.Context(), threadID)
	_, missing := w.threads.Retry(t.Context(), "missing")

	require.ErrorIs(t, err, thread.ErrNotFailed)
	require.ErrorIs(t, missing, thread.ErrNotFound)
}
