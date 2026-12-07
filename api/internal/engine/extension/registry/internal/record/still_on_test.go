package record_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record"
)

func TestStillOn_IsADistinctRefusal(t *testing.T) {
	err := record.StillOn{ID: "quill"}

	require.ErrorIs(t, err, record.ErrStillOn)
	assert.Equal(t, record.ExitStillOn, err.Exit())
	assert.Contains(t, err.Error(), "Turn it off in Crowbar first")
}
