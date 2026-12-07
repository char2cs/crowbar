package manifest_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
)

func TestBadPackage_NamesTheKeyAndTheReason(t *testing.T) {
	_, err := manifest.Parse(edited(t, "program: gh,", "program: ./gh,"))

	require.ErrorIs(t, err, manifest.ErrBadPackage)
	assert.Contains(t, err.Error(), "grants.process.gh.program")
	assert.Contains(t, err.Error(), "bare program name")
}

func TestBadPackage_IsNotNeedsNewer(t *testing.T) {
	err := manifest.BadPackage{Key: "id", Reason: "is required"}

	require.ErrorIs(t, err, manifest.ErrBadPackage)
	require.NotErrorIs(t, err, manifest.ErrNeedsNewer)
	assert.Equal(t, "bad package: id: is required", err.Error())
}
