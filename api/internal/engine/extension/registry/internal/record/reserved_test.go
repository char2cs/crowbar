package record_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record"
)

func TestReserved_IsADistinctRefusal(t *testing.T) {
	err := record.Reserved{ID: "git"}

	require.ErrorIs(t, err, record.ErrReserved)
	assert.Equal(t, record.ExitReserved, err.Exit())
	assert.Contains(t, err.Error(), "id is reserved: git")
}
