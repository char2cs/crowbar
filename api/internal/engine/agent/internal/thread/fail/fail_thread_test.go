package fail_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/internal/fixture"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/fault"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/state"
)

func TestThreadsFail_ShowsTheFailureInPlaceKeepingThePrompt(t *testing.T) {
	w := fixture.NewWorld(t)
	w.Pending(t, fixture.ThreadID)

	record, err := w.Threads.Fail(t.Context(), fixture.ThreadID, "no directory")

	require.NoError(t, err)
	assert.Equal(t, state.Failed, record.State)
	assert.Equal(t, "no directory", record.Reason)
	assert.Equal(t, "hello", record.Prompt)
	assert.Equal(t, fixture.FolderDir, record.Cwd)
}

func TestThreadsFail_ARepeatKeepsTheFirstReason(t *testing.T) {
	w := fixture.NewWorld(t)
	w.Pending(t, fixture.ThreadID)
	_, err := w.Threads.Fail(t.Context(), fixture.ThreadID, "first")
	require.NoError(t, err)
	facts := w.H.FactCount(t)

	record, err := w.Threads.Fail(t.Context(), fixture.ThreadID, "second")

	require.NoError(t, err)
	assert.Equal(t, "first", record.Reason)
	assert.Equal(t, facts, w.H.FactCount(t))
}

func TestThreadsFail_AMissingThread(t *testing.T) {
	w := fixture.NewWorld(t)

	_, err := w.Threads.Fail(t.Context(), "missing", "x")

	require.ErrorIs(t, err, fault.ErrNotFound)
}
