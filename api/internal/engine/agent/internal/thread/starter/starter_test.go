package starter_test

import (
	"testing"

	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/internal/fixture"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestThreadsStart_MovesPendingToReadyAndDeliversThePrompt(t *testing.T) {
	w := fixture.NewWorld(t)
	w.Pending(t, fixture.ThreadID)

	record, err := w.Threads.Start(t.Context(), fixture.ThreadID)

	require.NoError(t, err)
	assert.Equal(t, modelrecord.StateReady, record.State)
	assert.Equal(t, map[string]string{fixture.ThreadID: "hello"}, w.Prompts.Delivered)
}

func TestThreadsStart_AThreadWithoutAPromptDeliversNothing(t *testing.T) {
	w := fixture.NewWorld(t)
	spec := w.Spec(fixture.ThreadID)
	spec.Prompt = ""
	_, err := w.Threads.Create(t.Context(), spec)
	require.NoError(t, err)

	_, err = w.Threads.Start(t.Context(), fixture.ThreadID)

	require.NoError(t, err)
	assert.Empty(t, w.Prompts.Delivered)
}

func TestThreadsStart_ARepeatDeliversOnce(t *testing.T) {
	w := fixture.NewWorld(t)
	w.Pending(t, fixture.ThreadID)
	_, err := w.Threads.Start(t.Context(), fixture.ThreadID)
	require.NoError(t, err)
	delete(w.Prompts.Delivered, fixture.ThreadID)

	_, err = w.Threads.Start(t.Context(), fixture.ThreadID)

	require.NoError(t, err)
	assert.Empty(t, w.Prompts.Delivered)
}

func TestThreadsStart_AFailedDeliveryFailsTheThreadKeepingThePrompt(t *testing.T) {
	w := fixture.NewWorld(t)
	w.Pending(t, fixture.ThreadID)
	w.Prompts.Err = assert.AnError

	_, err := w.Threads.Start(t.Context(), fixture.ThreadID)

	require.ErrorIs(t, err, assert.AnError)
	record, getErr := w.Threads.Get(t.Context(), fixture.ThreadID)
	require.NoError(t, getErr)
	assert.Equal(t, modelrecord.StateFailed, record.State)
	assert.Equal(t, "hello", record.Prompt)
}

func TestThreadsStart_RefusesAFailedThreadAndAMissingOne(t *testing.T) {
	w := fixture.NewWorld(t)
	w.Pending(t, fixture.ThreadID)
	_, err := w.Threads.Fail(t.Context(), fixture.ThreadID, "boom")
	require.NoError(t, err)

	_, failedErr := w.Threads.Start(t.Context(), fixture.ThreadID)
	_, missingErr := w.Threads.Start(t.Context(), "missing")

	require.ErrorIs(t, failedErr, modelrecord.ErrNotPending)
	require.ErrorIs(t, missingErr, modelrecord.ErrNotFound)
}
