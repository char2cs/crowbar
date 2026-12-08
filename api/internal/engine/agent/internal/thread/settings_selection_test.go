package thread_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

func TestThreadsSetSelection(t *testing.T) {
	w := newWorld(t)
	w.pending(t, threadID)

	require.NoError(t, w.threads.SetSelection(t.Context(), threadID, "opus", "high"))

	record, err := w.threads.Get(t.Context(), threadID)
	require.NoError(t, err)
	assert.Equal(t, "opus", record.Model)
	assert.Equal(t, "high", record.Effort)
	require.ErrorIs(t, w.threads.SetSelection(t.Context(), "missing", "m", "e"), thread.ErrNotFound)
}
