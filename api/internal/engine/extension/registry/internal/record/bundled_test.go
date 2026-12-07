package record_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record"
)

func TestBundled_IsADistinctRefusal(t *testing.T) {
	err := record.Bundled{ID: "git"}

	require.ErrorIs(t, err, record.ErrBundled)
	assert.Equal(t, record.ExitBundled, err.Exit())
	assert.Contains(t, err.Error(), "bundled extensions can be turned off")
}
