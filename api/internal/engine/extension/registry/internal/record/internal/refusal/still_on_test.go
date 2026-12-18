package refusal_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record/internal/refusal"
)

func TestStillOn_IsADistinctRefusal(t *testing.T) {
	err := refusal.StillOn{ID: "quill"}

	require.ErrorIs(t, err, refusal.ErrStillOn)
	assert.Equal(t, refusal.ExitStillOn, err.Exit())
	assert.Contains(t, err.Error(), "Turn it off in Crowbar first")
}
