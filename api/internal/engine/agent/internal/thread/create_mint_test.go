package thread_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

func TestThreadsMint_StartsReadyWithCwdFromPlacement(t *testing.T) {
	w := newWorld(t)
	w.footers[folderKey] = true
	spec := w.spec(threadID)
	spec.Prompt = ""

	record, err := w.threads.Mint(t.Context(), spec)

	require.NoError(t, err)
	assert.Equal(t, thread.StateReady, record.State)
	assert.Equal(t, folderDir, record.Cwd)
	again, err := w.threads.Mint(t.Context(), spec)
	require.NoError(t, err)
	assert.Equal(t, record, again)
}

func TestThreadsMint_RefusesAPrompt(t *testing.T) {
	w := newWorld(t)

	_, err := w.threads.Mint(t.Context(), w.spec(threadID))

	require.ErrorIs(t, err, thread.ErrMintWithPrompt)
}
