package setter_test

import (
	"testing"

	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/internal/fixture"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestThreadsSetPermissionLevel_StoresADeclaredLevelAsExplicit(t *testing.T) {
	w := fixture.NewWorld(t)
	w.Pending(t, fixture.ThreadID)

	require.NoError(t, w.Threads.SetPermissionLevel(t.Context(), fixture.ThreadID, "plan"))

	record, err := w.Threads.Get(t.Context(), fixture.ThreadID)
	require.NoError(t, err)
	assert.Equal(t, "plan", record.PermissionLevel)
	assert.True(t, record.PermissionLevelExplicit)
}

func TestThreadsSetPermissionLevel_RefusesWhatTheProviderDoesNotDeclare(t *testing.T) {
	w := fixture.NewWorld(t)
	w.Pending(t, fixture.ThreadID)

	err := w.Threads.SetPermissionLevel(t.Context(), fixture.ThreadID, "yolo")

	require.ErrorIs(t, err, modelrecord.ErrUnknownLevel)
	record, getErr := w.Threads.Get(t.Context(), fixture.ThreadID)
	require.NoError(t, getErr)
	assert.False(t, record.PermissionLevelExplicit)
}

func TestThreadsSetPermissionLevel_AMissingThread(t *testing.T) {
	w := fixture.NewWorld(t)

	err := w.Threads.SetPermissionLevel(t.Context(), "missing", "plan")

	require.ErrorIs(t, err, modelrecord.ErrNotFound)
}
