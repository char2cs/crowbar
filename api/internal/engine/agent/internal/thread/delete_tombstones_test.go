package thread_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

func TestDeleteTombstones_SurviveAReopenedThread(t *testing.T) {
	w := newWorld(t)
	w.pending(t, threadID)
	require.NoError(t, w.threads.Delete(t.Context(), threadID))

	reopened, err := thread.New(t.Context(), thread.CreateDeps{
		DB:          w.h.db,
		Records:     w.h.records,
		Running:     w.running,
		Placement:   w.placement,
		Footers:     w.footers,
		Roots:       fakeRoots{},
		Permissions: fakePermissions{fallback: "default"},
		Now:         createdAt,
	})
	require.NoError(t, err)

	_, createErr := reopened.Create(t.Context(), w.spec(threadID))
	require.ErrorIs(t, createErr, thread.ErrDeleted)
}
