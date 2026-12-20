package creator_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreatorMint_StartsReadyWithCwdFromPlacement(t *testing.T) {
	w := newWorld()
	w.footer = true
	in := spec(threadID)
	in.Prompt = ""

	got, err := w.creating.Mint(t.Context(), in)

	require.NoError(t, err)
	assert.Equal(t, record.StateReady, got.State)
	assert.Equal(t, folderDir, got.Cwd)
	again, err := w.creating.Mint(t.Context(), in)
	require.NoError(t, err)
	assert.Equal(t, got, again)
}

func TestCreatorMint_RefusesAPrompt(t *testing.T) {
	_, err := newWorld().creating.Mint(t.Context(), spec(threadID))

	require.ErrorIs(t, err, record.ErrMintWithPrompt)
}
