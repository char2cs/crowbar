package create_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/internal/fixture"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/fault"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/state"
)

func TestThreadsMint_StartsReadyWithCwdFromPlacement(t *testing.T) {
	w := fixture.NewWorld(t)
	w.Footers[fixture.OwnerID] = true
	spec := w.Spec(fixture.ThreadID)
	spec.Prompt = ""

	record, err := w.Threads.Mint(t.Context(), spec)

	require.NoError(t, err)
	assert.Equal(t, state.Ready, record.State)
	assert.Equal(t, fixture.FolderDir, record.Cwd)
	again, err := w.Threads.Mint(t.Context(), spec)
	require.NoError(t, err)
	assert.Equal(t, record, again)
}

func TestThreadsMint_RefusesAPrompt(t *testing.T) {
	w := fixture.NewWorld(t)

	_, err := w.Threads.Mint(t.Context(), w.Spec(fixture.ThreadID))

	require.ErrorIs(t, err, fault.ErrMintWithPrompt)
}
