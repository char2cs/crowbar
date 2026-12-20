package setter_test

import (
	"testing"

	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/internal/fixture"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestThreadsSetSelection(t *testing.T) {
	w := fixture.NewWorld(t)
	w.Pending(t, fixture.ThreadID)

	require.NoError(t, w.Threads.SetSelection(t.Context(), fixture.ThreadID, "opus", "high"))

	record, err := w.Threads.Get(t.Context(), fixture.ThreadID)
	require.NoError(t, err)
	assert.Equal(t, "opus", record.Model)
	assert.Equal(t, "high", record.Effort)
	require.ErrorIs(t, w.Threads.SetSelection(t.Context(), "missing", "m", "e"), modelrecord.ErrNotFound)
}
