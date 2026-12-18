package importer_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/internal/fixture/fake"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/internal/fixture"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/fault"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/state"
)

func TestThreadsImport_StoresTheRecordAndPlacesItWithItsOrder(t *testing.T) {
	w := fixture.NewWorld(t)
	spec := importSpec(fixture.ThreadID)
	spec.Folder = fixture.FolderKey
	spec.ParentThread = "parent"
	spec.Order = 4

	record, err := w.Threads.Import(t.Context(), spec)

	require.NoError(t, err)
	assert.Equal(t, state.Ready, record.State)
	assert.Equal(t, "Old chat", record.Title)
	assert.Equal(t, []fake.Placed{{
		Space:     fixture.SpaceID,
		Thread:    fixture.ThreadID,
		Placement: folder.Placement{Folder: fixture.FolderKey, ParentThread: domain.ThreadID("parent"), Order: 4},
	}}, w.Placement.Placed)
}

func TestThreadsImport_IsIdempotentOnTheId(t *testing.T) {
	w := fixture.NewWorld(t)
	first, err := w.Threads.Import(t.Context(), importSpec(fixture.ThreadID))
	require.NoError(t, err)

	again, err := w.Threads.Import(t.Context(), importSpec(fixture.ThreadID))

	require.NoError(t, err)
	assert.Equal(t, first, again)
	assert.Len(t, w.Placement.Placed, 1)
}

func TestThreadsImport_AForgottenIdWritesNothing(t *testing.T) {
	w := fixture.NewWorld(t)
	w.Pending(t, fixture.ThreadID)
	_, deleteErr := w.Threads.Delete(t.Context(), fixture.ThreadID)
	require.NoError(t, deleteErr)

	_, err := w.Threads.Import(t.Context(), importSpec(fixture.ThreadID))

	require.ErrorIs(t, err, fault.ErrDeleted)
}

func TestThreadsImport_RejectsAnUnknownSurface(t *testing.T) {
	w := fixture.NewWorld(t)
	spec := importSpec(fixture.ThreadID)
	spec.Surface = "voice"

	_, err := w.Threads.Import(t.Context(), spec)

	require.ErrorIs(t, err, fault.ErrUnknownSurface)
}

func TestThreadsImport_AFailedPlacementLeavesNoRecordAndRetries(t *testing.T) {
	w := fixture.NewWorld(t)
	w.Placement.Fail = errors.New("place failed")

	_, err := w.Threads.Import(t.Context(), importSpec(fixture.ThreadID))

	require.ErrorContains(t, err, "place failed")
	_, getErr := w.Threads.Get(t.Context(), fixture.ThreadID)
	require.ErrorIs(t, getErr, fault.ErrNotFound)
	w.Placement.Fail = nil
	_, err = w.Threads.Import(t.Context(), importSpec(fixture.ThreadID))
	require.NoError(t, err)
}
