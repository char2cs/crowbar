package thread_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

func TestThreadsFail_ShowsTheFailureInPlaceKeepingThePrompt(t *testing.T) {
	w := newWorld(t)
	w.pending(t, threadID)

	record, err := w.threads.Fail(t.Context(), threadID, "no directory")

	require.NoError(t, err)
	assert.Equal(t, thread.StateFailed, record.State)
	assert.Equal(t, "no directory", record.Reason)
	assert.Equal(t, "hello", record.Prompt)
	assert.Equal(t, folderDir, record.Cwd)
}

func TestThreadsFail_ARepeatKeepsTheFirstReason(t *testing.T) {
	w := newWorld(t)
	w.pending(t, threadID)
	_, err := w.threads.Fail(t.Context(), threadID, "first")
	require.NoError(t, err)
	facts := w.h.factCount(t)

	record, err := w.threads.Fail(t.Context(), threadID, "second")

	require.NoError(t, err)
	assert.Equal(t, "first", record.Reason)
	assert.Equal(t, facts, w.h.factCount(t))
}

func TestThreadsFail_AMissingThread(t *testing.T) {
	w := newWorld(t)

	_, err := w.threads.Fail(t.Context(), "missing", "x")

	require.ErrorIs(t, err, thread.ErrNotFound)
}
