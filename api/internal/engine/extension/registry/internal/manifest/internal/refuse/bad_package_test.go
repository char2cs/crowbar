package refuse_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
)

func TestBadPackage(t *testing.T) {
	var err error = refuse.BadPackage{Key: "id", Reason: "is required"}

	require.ErrorIs(t, err, refuse.ErrBadPackage)
	assert.EqualError(t, err, "bad package: id: is required")
}
