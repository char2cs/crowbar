package creator_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/creator"

	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/internal/fixture"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/internal/fixture/fake"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

func TestThreadsCreate_Cwd(t *testing.T) {
	tests := []struct {
		name   string
		footer bool
		mutate func(*creator.Spec)
		cwd    string
	}{
		{"set from the folder path at once", false, func(*creator.Spec) {}, fixture.FolderDir},
		{"left empty when the owner declares a footer", true, func(*creator.Spec) {}, ""},
		{"set for a terminal thread made without the modal", true, func(s *creator.Spec) {
			s.Surface, s.Prompt = model.SurfaceTerminal, ""
		}, fixture.FolderDir},
		{"falls back to the space root without a folder", false, func(s *creator.Spec) { s.Folder = "" }, fake.RootDir},
		{"an explicit cwd wins", true, func(s *creator.Spec) { s.Cwd = "/given" }, "/given"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := fixture.NewWorld(t)
			w.Footers[fixture.OwnerID] = tc.footer
			spec := w.Spec(fixture.ThreadID)
			tc.mutate(&spec)

			record, err := w.Threads.Create(t.Context(), spec)

			require.NoError(t, err)
			assert.Equal(t, tc.cwd, record.Cwd)
			assert.Equal(t, modelrecord.StatePending, record.State)
		})
	}
}

func TestThreadsCreate_StoresThePromptPlacesTheThreadAndSeedsTheLevel(t *testing.T) {
	w := fixture.NewWorld(t)
	spec := w.Spec(fixture.ThreadID)
	spec.ParentThread = "parent"

	record, err := w.Threads.Create(t.Context(), spec)

	require.NoError(t, err)
	assert.Equal(t, "hello", record.Prompt)
	assert.Equal(t, "default", record.PermissionLevel)
	assert.False(t, record.PermissionLevelExplicit)
	assert.Equal(t, []fake.Placed{{
		Space:     fixture.SpaceID,
		Thread:    fixture.ThreadID,
		Placement: folder.Placement{Folder: fixture.FolderKey, ParentThread: domainthread.ID("parent")},
	}}, w.Placement.Placed)
}

func TestThreadsCreate_IsIdempotentOnTheId(t *testing.T) {
	w := fixture.NewWorld(t)
	first := w.Pending(t, fixture.ThreadID)

	again, err := w.Threads.Create(t.Context(), w.Spec(fixture.ThreadID))

	require.NoError(t, err)
	assert.Equal(t, first, again)
	assert.Len(t, w.Placement.Placed, 1)
}

func TestThreadsCreate_AForgottenIdWritesNothing(t *testing.T) {
	w := fixture.NewWorld(t)
	w.Pending(t, fixture.ThreadID)
	_, deleteErr := w.Threads.Delete(t.Context(), fixture.ThreadID)
	require.NoError(t, deleteErr)
	before := w.H.FactCount(t)

	_, err := w.Threads.Create(t.Context(), w.Spec(fixture.ThreadID))

	require.ErrorIs(t, err, modelrecord.ErrDeleted)
	assert.Equal(t, before, w.H.FactCount(t))
	_, getErr := w.Threads.Get(t.Context(), fixture.ThreadID)
	require.ErrorIs(t, getErr, modelrecord.ErrNotFound)
}

func TestThreadsCreate_RejectsAnUnknownSurface(t *testing.T) {
	w := fixture.NewWorld(t)
	spec := w.Spec(fixture.ThreadID)
	spec.Surface = "voice"

	_, err := w.Threads.Create(t.Context(), spec)

	require.ErrorIs(t, err, modelrecord.ErrUnknownSurface)
}

func TestThreadsCreate_AFailedPlacementLeavesNoRecordAndRetries(t *testing.T) {
	w := fixture.NewWorld(t)
	w.Placement.Fail = errors.New("place failed")

	_, err := w.Threads.Create(t.Context(), w.Spec(fixture.ThreadID))

	require.ErrorContains(t, err, "place failed")
	_, getErr := w.Threads.Get(t.Context(), fixture.ThreadID)
	require.ErrorIs(t, getErr, modelrecord.ErrNotFound)
	w.Placement.Fail = nil
	w.Pending(t, fixture.ThreadID)
	assert.Len(t, w.Placement.Placed, 1)
}
