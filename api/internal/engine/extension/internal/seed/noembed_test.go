//go:build !gitBundle

package seed_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/seed"
)

func TestEmbedded_EmptyWithoutGitBundle(
	t *testing.T,
) {
	carried, err := seed.Embedded()

	require.NoError(t, err)
	require.Empty(t, carried)
}
