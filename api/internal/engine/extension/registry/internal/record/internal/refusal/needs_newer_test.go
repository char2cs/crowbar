package refusal_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record/internal/refusal"
)

func TestNeedsNewer_IsADistinctRefusal(t *testing.T) {
	err := refusal.NeedsNewer{ID: "quill"}

	require.ErrorIs(t, err, refusal.ErrNeedsNewer)
	assert.Equal(t, refusal.ExitNeedsNewer, err.Exit())
	assert.Contains(t, err.Error(), "needs a newer Crowbar: quill")
}

func TestNeedsNewer_SharesTheManifestSentinel(t *testing.T) {
	assert.Same(t, manifest.ErrNeedsNewer, refusal.ErrNeedsNewer)
	assert.Equal(t, manifest.NeedsNewerReason, refusal.NeedsNewerReason)
}
