package thread_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record/creation"
)

func TestThreadRename_SetsTheTitle(t *testing.T) {
	threads := newThreads(t, false, nil)
	_, err := threads.Create(t.Context(), quietSpec())
	require.NoError(t, err)

	require.NoError(t, threads.Rename(t.Context(), threadID, "Named", "user"))
	got, err := threads.Get(t.Context(), threadID)

	require.NoError(t, err)
	assert.Equal(t, "Named", got.Title)
}

func TestThreadDelete_ForgetsTheThreadAndItsSubtree(t *testing.T) {
	threads := newThreads(t, false, nil)
	_, err := threads.Create(t.Context(), quietSpec())
	require.NoError(t, err)

	ids, err := threads.Delete(t.Context(), threadID)
	_, getErr := threads.Get(t.Context(), threadID)

	require.NoError(t, err)
	assert.Equal(t, []string{threadID}, ids)
	require.ErrorIs(t, getErr, record.ErrNotFound)
}

func TestThreadImport_StoresTheImportedThread(t *testing.T) {
	threads := newThreads(t, false, nil)

	got, err := threads.Import(t.Context(), creation.ImportSpec{ID: threadID, SpaceID: "s1", Surface: model.SurfaceChat})

	require.NoError(t, err)
	assert.Equal(t, threadID, got.ID)
}

func TestThreadMoves_RefuseARequestThatIsNotPending(t *testing.T) {
	threads := newThreads(t, false, nil)
	_, err := threads.Create(t.Context(), quietSpec())
	require.NoError(t, err)

	applyErr := threads.ApplyMove(t.Context(), threadID, "req", "note")
	failErr := threads.FailMove(t.Context(), threadID, "req", "reason")

	require.ErrorIs(t, applyErr, record.ErrNoPendingMove)
	require.ErrorIs(t, failErr, record.ErrNoPendingMove)
}
