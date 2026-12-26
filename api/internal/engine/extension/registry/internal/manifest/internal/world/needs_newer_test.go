package world_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/world"
)

func TestNeedsNewer(t *testing.T) {
	var err error = world.NeedsNewer{Key: "world", Reason: "too new"}

	require.ErrorIs(t, err, world.ErrNeedsNewer)
	require.EqualError(t, err, world.ErrNeedsNewer.Error()+": world: too new")
	assert.Equal(t, "needs a newer Crowbar", world.NeedsNewerReason)
}
