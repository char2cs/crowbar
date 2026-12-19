package thread_test

import (
	"errors"
	"testing"

	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

func TestThreadsImport_StoresTheRecordAndPlacesItWithItsOrder(t *testing.T) {
	w := newWorld(t)
	spec := importSpec(threadID)
	spec.Folder = folderKey
	spec.ParentThread = "parent"
	spec.Order = 4

	record, err := w.threads.Import(t.Context(), spec)

	require.NoError(t, err)
	assert.Equal(t, thread.StateReady, record.State)
	assert.Equal(t, "Old chat", record.Title)
	assert.Equal(t, []placed{{
		space:     spaceID,
		thread:    threadID,
		placement: folder.Placement{Folder: folderKey, ParentThread: domainthread.ID("parent"), Order: 4},
	}}, w.placement.placed)
}

func TestThreadsImport_IsIdempotentOnTheId(t *testing.T) {
	w := newWorld(t)
	first, err := w.threads.Import(t.Context(), importSpec(threadID))
	require.NoError(t, err)

	again, err := w.threads.Import(t.Context(), importSpec(threadID))

	require.NoError(t, err)
	assert.Equal(t, first, again)
	assert.Len(t, w.placement.placed, 1)
}

func TestThreadsImport_AForgottenIdWritesNothing(t *testing.T) {
	w := newWorld(t)
	w.pending(t, threadID)
	_, deleteErr := w.threads.Delete(t.Context(), threadID)
	require.NoError(t, deleteErr)

	_, err := w.threads.Import(t.Context(), importSpec(threadID))

	require.ErrorIs(t, err, thread.ErrDeleted)
}

func TestThreadsImport_RejectsAnUnknownSurface(t *testing.T) {
	w := newWorld(t)
	spec := importSpec(threadID)
	spec.Surface = "voice"

	_, err := w.threads.Import(t.Context(), spec)

	require.ErrorIs(t, err, thread.ErrUnknownSurface)
}

func TestThreadsImport_AFailedPlacementLeavesNoRecordAndRetries(t *testing.T) {
	w := newWorld(t)
	w.placement.fail = errors.New("place failed")

	_, err := w.threads.Import(t.Context(), importSpec(threadID))

	require.ErrorContains(t, err, "place failed")
	_, getErr := w.threads.Get(t.Context(), threadID)
	require.ErrorIs(t, getErr, thread.ErrNotFound)
	w.placement.fail = nil
	_, err = w.threads.Import(t.Context(), importSpec(threadID))
	require.NoError(t, err)
}
