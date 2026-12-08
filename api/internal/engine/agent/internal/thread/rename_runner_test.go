package thread_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

func TestThreadsRenameByRunner_RenamesTheRunnersThread(t *testing.T) {
	w := newWorld(t)
	w.pending(t, threadID)
	w.runners["r1"] = threadID

	require.NoError(t, w.threads.RenameByRunner(t.Context(), "r1", "Named", "agent"))

	record, err := w.threads.Get(t.Context(), threadID)
	require.NoError(t, err)
	assert.Equal(t, "Named", record.Title)
}

func TestThreadsRenameByRunner_ARunnerThatIsNotLive(t *testing.T) {
	w := newWorld(t)

	err := w.threads.RenameByRunner(t.Context(), "gone", "x", "agent")

	require.ErrorIs(t, err, thread.ErrNoLiveRunner)
}
