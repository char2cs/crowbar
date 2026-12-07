package manifest_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
)

func TestNeedsNewer_IsADistinctClass(t *testing.T) {
	err := manifest.NeedsNewer{Key: "world", Reason: "too new"}

	require.ErrorIs(t, err, manifest.ErrNeedsNewer)
	require.NotErrorIs(t, err, manifest.ErrBadPackage)
	assert.Equal(t, "needs a newer Crowbar: world: too new", err.Error())
}
