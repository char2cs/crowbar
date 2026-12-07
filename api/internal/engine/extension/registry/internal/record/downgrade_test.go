package record_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record"
)

func TestDowngrade_IsADistinctRefusal(t *testing.T) {
	err := record.Downgrade{Installed: "2.0.0", Offered: "1.0.0"}

	require.ErrorIs(t, err, record.ErrDowngrade)
	assert.Equal(t, record.ExitDowngrade, err.Exit())
	assert.Contains(t, err.Error(), "1.0.0 is below installed 2.0.0")
}
