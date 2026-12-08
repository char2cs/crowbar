package thread_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

func TestThreadsStart_MovesPendingToReadyAndDeliversThePrompt(t *testing.T) {
	w := newWorld(t)
	w.pending(t, threadID)

	record, err := w.threads.Start(t.Context(), threadID)

	require.NoError(t, err)
	assert.Equal(t, thread.StateReady, record.State)
	assert.Equal(t, map[string]string{threadID: "hello"}, w.prompts.delivered)
}

func TestThreadsStart_AThreadWithoutAPromptDeliversNothing(t *testing.T) {
	w := newWorld(t)
	spec := w.spec(threadID)
	spec.Prompt = ""
	_, err := w.threads.Create(t.Context(), spec)
	require.NoError(t, err)

	_, err = w.threads.Start(t.Context(), threadID)

	require.NoError(t, err)
	assert.Empty(t, w.prompts.delivered)
}

func TestThreadsStart_ARepeatDeliversOnce(t *testing.T) {
	w := newWorld(t)
	w.pending(t, threadID)
	_, err := w.threads.Start(t.Context(), threadID)
	require.NoError(t, err)
	delete(w.prompts.delivered, threadID)

	_, err = w.threads.Start(t.Context(), threadID)

	require.NoError(t, err)
	assert.Empty(t, w.prompts.delivered)
}

func TestThreadsStart_AFailedDeliveryFailsTheThreadKeepingThePrompt(t *testing.T) {
	w := newWorld(t)
	w.pending(t, threadID)
	w.prompts.err = assert.AnError

	_, err := w.threads.Start(t.Context(), threadID)

	require.ErrorIs(t, err, assert.AnError)
	record, getErr := w.threads.Get(t.Context(), threadID)
	require.NoError(t, getErr)
	assert.Equal(t, thread.StateFailed, record.State)
	assert.Equal(t, "hello", record.Prompt)
}

func TestThreadsStart_RefusesAFailedThreadAndAMissingOne(t *testing.T) {
	w := newWorld(t)
	w.pending(t, threadID)
	_, err := w.threads.Fail(t.Context(), threadID, "boom")
	require.NoError(t, err)

	_, failedErr := w.threads.Start(t.Context(), threadID)
	_, missingErr := w.threads.Start(t.Context(), "missing")

	require.ErrorIs(t, failedErr, thread.ErrNotPending)
	require.ErrorIs(t, missingErr, thread.ErrNotFound)
}
