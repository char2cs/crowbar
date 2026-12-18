package retry_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/internal/fixture"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/fault"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/state"
)

func TestThreadsRetry_ReturnsAFailedThreadToPendingThenItStarts(t *testing.T) {
	w := fixture.NewWorld(t)
	w.Pending(t, fixture.ThreadID)
	_, err := w.Threads.Fail(t.Context(), fixture.ThreadID, "boom")
	require.NoError(t, err)

	pending, err := w.Threads.Retry(t.Context(), fixture.ThreadID)
	require.NoError(t, err)
	started, startErr := w.Threads.Start(t.Context(), fixture.ThreadID)

	assert.Equal(t, state.Pending, pending.State)
	assert.Empty(t, pending.Reason)
	assert.Equal(t, "hello", pending.Prompt)
	require.NoError(t, startErr)
	assert.Equal(t, state.Ready, started.State)
	assert.Equal(t, map[string]string{fixture.ThreadID: "hello"}, w.Prompts.Delivered)
}

func TestThreadsRetry_RefusesAThreadThatDidNotFail(t *testing.T) {
	w := fixture.NewWorld(t)
	w.Pending(t, fixture.ThreadID)

	_, err := w.Threads.Retry(t.Context(), fixture.ThreadID)
	_, missing := w.Threads.Retry(t.Context(), "missing")

	require.ErrorIs(t, err, fault.ErrNotFailed)
	require.ErrorIs(t, missing, fault.ErrNotFound)
}
