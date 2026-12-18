package refusal_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record/internal/refusal"
)

func TestBundled_IsADistinctRefusal(t *testing.T) {
	err := refusal.Bundled{ID: "git"}

	require.ErrorIs(t, err, refusal.ErrBundled)
	assert.Equal(t, refusal.ExitBundled, err.Exit())
	assert.Contains(t, err.Error(), "bundled extensions can be turned off")
}
