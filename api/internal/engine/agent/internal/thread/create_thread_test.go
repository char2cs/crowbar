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

func TestThreadsCreate_Cwd(t *testing.T) {
	tests := []struct {
		name   string
		footer bool
		mutate func(*thread.CreateSpec)
		cwd    string
	}{
		{"set from the folder path at once", false, func(*thread.CreateSpec) {}, folderDir},
		{"left empty when the owner declares a footer", true, func(*thread.CreateSpec) {}, ""},
		{"set for a terminal thread made without the modal", true, func(s *thread.CreateSpec) {
			s.Surface, s.Prompt = thread.SurfaceTerminal, ""
		}, folderDir},
		{"falls back to the space root without a folder", false, func(s *thread.CreateSpec) { s.Folder = "" }, rootDir},
		{"an explicit cwd wins", true, func(s *thread.CreateSpec) { s.Cwd = "/given" }, "/given"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t)
			w.footers[ownerID] = tc.footer
			spec := w.spec(threadID)
			tc.mutate(&spec)

			record, err := w.threads.Create(t.Context(), spec)

			require.NoError(t, err)
			assert.Equal(t, tc.cwd, record.Cwd)
			assert.Equal(t, thread.StatePending, record.State)
		})
	}
}

func TestThreadsCreate_StoresThePromptPlacesTheThreadAndSeedsTheLevel(t *testing.T) {
	w := newWorld(t)
	spec := w.spec(threadID)
	spec.ParentThread = "parent"

	record, err := w.threads.Create(t.Context(), spec)

	require.NoError(t, err)
	assert.Equal(t, "hello", record.Prompt)
	assert.Equal(t, "default", record.PermissionLevel)
	assert.False(t, record.PermissionLevelExplicit)
	assert.Equal(t, []placed{{
		space:     spaceID,
		thread:    threadID,
		placement: folder.Placement{Folder: folderKey, ParentThread: domainthread.ID("parent")},
	}}, w.placement.placed)
}

func TestThreadsCreate_IsIdempotentOnTheId(t *testing.T) {
	w := newWorld(t)
	first := w.pending(t, threadID)

	again, err := w.threads.Create(t.Context(), w.spec(threadID))

	require.NoError(t, err)
	assert.Equal(t, first, again)
	assert.Len(t, w.placement.placed, 1)
}

func TestThreadsCreate_AForgottenIdWritesNothing(t *testing.T) {
	w := newWorld(t)
	w.pending(t, threadID)
	_, deleteErr := w.threads.Delete(t.Context(), threadID)
	require.NoError(t, deleteErr)
	before := w.h.factCount(t)

	_, err := w.threads.Create(t.Context(), w.spec(threadID))

	require.ErrorIs(t, err, thread.ErrDeleted)
	assert.Equal(t, before, w.h.factCount(t))
	_, getErr := w.threads.Get(t.Context(), threadID)
	require.ErrorIs(t, getErr, thread.ErrNotFound)
}

func TestThreadsCreate_RejectsAnUnknownSurface(t *testing.T) {
	w := newWorld(t)
	spec := w.spec(threadID)
	spec.Surface = "voice"

	_, err := w.threads.Create(t.Context(), spec)

	require.ErrorIs(t, err, thread.ErrUnknownSurface)
}

func TestThreadsCreate_AFailedPlacementLeavesNoRecordAndRetries(t *testing.T) {
	w := newWorld(t)
	w.placement.fail = errors.New("place failed")

	_, err := w.threads.Create(t.Context(), w.spec(threadID))

	require.ErrorContains(t, err, "place failed")
	_, getErr := w.threads.Get(t.Context(), threadID)
	require.ErrorIs(t, getErr, thread.ErrNotFound)
	w.placement.fail = nil
	w.pending(t, threadID)
	assert.Len(t, w.placement.placed, 1)
}
