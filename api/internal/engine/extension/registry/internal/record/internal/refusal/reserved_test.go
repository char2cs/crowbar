package refusal_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record/internal/refusal"
)

func TestReserved_IsADistinctRefusal(t *testing.T) {
	err := refusal.Reserved{ID: "git"}

	require.ErrorIs(t, err, refusal.ErrReserved)
	assert.Equal(t, refusal.ExitReserved, err.Exit())
	assert.Contains(t, err.Error(), "id is reserved: git")
}
