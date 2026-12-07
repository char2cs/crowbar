package record_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record"
)

func TestDigestMismatch_IsADistinctRefusal(t *testing.T) {
	err := record.DigestMismatch{Version: "1.0.0"}

	require.ErrorIs(t, err, record.ErrDigestMismatch)
	assert.Equal(t, record.ExitDigestMismatch, err.Exit())
	assert.Contains(t, err.Error(), "a different package with this version is installed")
}
