package thread_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

func TestThreadsSetPermissionLevel_StoresADeclaredLevelAsExplicit(t *testing.T) {
	w := newWorld(t)
	w.pending(t, threadID)

	require.NoError(t, w.threads.SetPermissionLevel(t.Context(), threadID, "plan"))

	record, err := w.threads.Get(t.Context(), threadID)
	require.NoError(t, err)
	assert.Equal(t, "plan", record.PermissionLevel)
	assert.True(t, record.PermissionLevelExplicit)
}

func TestThreadsSetPermissionLevel_RefusesWhatTheProviderDoesNotDeclare(t *testing.T) {
	w := newWorld(t)
	w.pending(t, threadID)

	err := w.threads.SetPermissionLevel(t.Context(), threadID, "yolo")

	require.ErrorIs(t, err, thread.ErrUnknownLevel)
	record, getErr := w.threads.Get(t.Context(), threadID)
	require.NoError(t, getErr)
	assert.False(t, record.PermissionLevelExplicit)
}

func TestThreadsSetPermissionLevel_AMissingThread(t *testing.T) {
	w := newWorld(t)

	err := w.threads.SetPermissionLevel(t.Context(), "missing", "plan")

	require.ErrorIs(t, err, thread.ErrNotFound)
}
