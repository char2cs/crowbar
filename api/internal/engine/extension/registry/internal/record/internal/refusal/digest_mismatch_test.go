package refusal_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record/internal/refusal"
)

func TestDigestMismatch_IsADistinctRefusal(t *testing.T) {
	err := refusal.DigestMismatch{Version: "1.0.0"}

	require.ErrorIs(t, err, refusal.ErrDigestMismatch)
	assert.Equal(t, refusal.ExitDigestMismatch, err.Exit())
	assert.Contains(t, err.Error(), "a different package with this version is installed")
}
