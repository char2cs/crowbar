package remover_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/internal/fixture"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
)

func TestThreadsDelete_RemovesTheThreadAndItsSubThreadsWithOneFactEach(t *testing.T) {
	w := fixture.NewWorld(t)
	for _, id := range []string{"root", "child", "other"} {
		w.Pending(t, id)
	}
	w.Subtree["root"] = []string{"root", "child"}

	ids, err := w.Threads.Delete(t.Context(), "root")

	require.NoError(t, err)
	assert.Equal(t, []string{"root", "child"}, ids)

	_, rootErr := w.Threads.Get(t.Context(), "root")
	_, childErr := w.Threads.Get(t.Context(), "child")
	_, otherErr := w.Threads.Get(t.Context(), "other")
	require.ErrorIs(t, rootErr, record.ErrNotFound)
	require.ErrorIs(t, childErr, record.ErrNotFound)
	require.NoError(t, otherErr)
	assert.Equal(t, 2, countNamed(w.H.Outbox.Names(), event.ThreadDeleted))
}

func TestThreadsDelete_RefusesWhileAnyThreadInTheSubtreeIsWorking(t *testing.T) {
	w := fixture.NewWorld(t)
	w.Pending(t, "root")
	w.Pending(t, "child")
	w.Subtree["root"] = []string{"root", "child"}
	w.Running.Begin("child")

	ids, err := w.Threads.Delete(t.Context(), "root")

	assert.Empty(t, ids)
	require.ErrorIs(t, err, record.ErrSubtreeWorking)
	_, getErr := w.Threads.Get(t.Context(), "root")
	require.NoError(t, getErr)
	assert.Empty(t, w.Stopper.Stopped)
}

func TestThreadsDeleteStopping_StopsEachWorkingThreadThenDeletes(t *testing.T) {
	w := fixture.NewWorld(t)
	w.Pending(t, "root")
	w.Pending(t, "child")
	w.Subtree["root"] = []string{"root", "child"}
	w.Running.Begin("child")

	ids, err := w.Threads.DeleteStopping(t.Context(), "root")

	require.NoError(t, err)
	assert.Equal(t, []string{"root", "child"}, ids)
	assert.Equal(t, []string{"child"}, w.Stopper.Stopped)
	_, getErr := w.Threads.Get(t.Context(), "child")
	require.ErrorIs(t, getErr, record.ErrNotFound)
}

func TestThreadsDelete_ARepeatIsHarmless(t *testing.T) {
	w := fixture.NewWorld(t)
	w.Pending(t, fixture.ThreadID)
	_, first := w.Threads.Delete(t.Context(), fixture.ThreadID)

	_, again := w.Threads.Delete(t.Context(), fixture.ThreadID)

	require.NoError(t, first)
	require.NoError(t, again)
	assert.Equal(t, 1, countNamed(w.H.Outbox.Names(), event.ThreadDeleted))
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
