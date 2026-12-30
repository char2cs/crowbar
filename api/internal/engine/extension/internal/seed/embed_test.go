//go:build gitBundle

package seed_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/seed"
)

func TestEmbedded_HoldsWhatTheListNames(
	t *testing.T,
) {
	carried, err := seed.Embedded()

	require.NoError(t, err)
	require.NotEmpty(t, carried)
	for _, member := range carried {
		assert.NotEmpty(t, member.Package, member.ID)
	}
}
