package renamer_test

import (
	"testing"

	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/internal/fixture"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestThreadsRenameByRunner_RenamesTheRunnersThread(t *testing.T) {
	w := fixture.NewWorld(t)
	w.Pending(t, fixture.ThreadID)
	w.Runners["r1"] = fixture.ThreadID

	require.NoError(t, w.Threads.RenameByRunner(t.Context(), "r1", "Named", "agent"))

	record, err := w.Threads.Get(t.Context(), fixture.ThreadID)
	require.NoError(t, err)
	assert.Equal(t, "Named", record.Title)
}

func TestThreadsRenameByRunner_ARunnerThatIsNotLive(t *testing.T) {
	w := fixture.NewWorld(t)

	err := w.Threads.RenameByRunner(t.Context(), "gone", "x", "agent")

	require.ErrorIs(t, err, modelrecord.ErrNoLiveRunner)
}
