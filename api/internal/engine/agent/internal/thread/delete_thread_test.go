package thread_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

func TestThreadsDelete_RemovesTheThreadAndItsSubThreadsWithOneFactEach(t *testing.T) {
	w := newWorld(t)
	for _, id := range []string{"root", "child", "other"} {
		w.pending(t, id)
	}
	w.subtree["root"] = []string{"root", "child"}

	ids, err := w.threads.Delete(t.Context(), "root")

	require.NoError(t, err)
	assert.Equal(t, []string{"root", "child"}, ids)

	_, rootErr := w.threads.Get(t.Context(), "root")
	_, childErr := w.threads.Get(t.Context(), "child")
	_, otherErr := w.threads.Get(t.Context(), "other")
	require.ErrorIs(t, rootErr, thread.ErrNotFound)
	require.ErrorIs(t, childErr, thread.ErrNotFound)
	require.NoError(t, otherErr)
	assert.Equal(t, 2, countNamed(w.h.outbox.names(), event.ThreadDeleted))
}

func TestThreadsDelete_RefusesWhileAnyThreadInTheSubtreeIsWorking(t *testing.T) {
	w := newWorld(t)
	w.pending(t, "root")
	w.pending(t, "child")
	w.subtree["root"] = []string{"root", "child"}
	w.running.Begin("child")

	ids, err := w.threads.Delete(t.Context(), "root")

	assert.Empty(t, ids)
	require.ErrorIs(t, err, thread.ErrSubtreeWorking)
	_, getErr := w.threads.Get(t.Context(), "root")
	require.NoError(t, getErr)
	assert.Empty(t, w.stopper.stopped)
}

func TestThreadsDeleteStopping_StopsEachWorkingThreadThenDeletes(t *testing.T) {
	w := newWorld(t)
	w.pending(t, "root")
	w.pending(t, "child")
	w.subtree["root"] = []string{"root", "child"}
	w.running.Begin("child")

	ids, err := w.threads.DeleteStopping(t.Context(), "root")

	require.NoError(t, err)
	assert.Equal(t, []string{"root", "child"}, ids)
	assert.Equal(t, []string{"child"}, w.stopper.stopped)
	_, getErr := w.threads.Get(t.Context(), "child")
	require.ErrorIs(t, getErr, thread.ErrNotFound)
}

func TestThreadsDelete_ARepeatIsHarmless(t *testing.T) {
	w := newWorld(t)
	w.pending(t, threadID)
	_, first := w.threads.Delete(t.Context(), threadID)

	_, again := w.threads.Delete(t.Context(), threadID)

	require.NoError(t, first)
	require.NoError(t, again)
	assert.Equal(t, 1, countNamed(w.h.outbox.names(), event.ThreadDeleted))
}

func countNamed(
	names []event.Name,
	want event.Name,
) (
	count int,
) {
	for _, name := range names {
		if name == want {
			count++
		}
	}
	return count
}
