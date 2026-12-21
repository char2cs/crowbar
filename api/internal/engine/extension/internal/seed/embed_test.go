//go:build gitBundle

package seed_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/seed"

	"github.com/stretchr/testify/require"
)

func TestEmbeddedGit_HoldsThePinnedPackage(t *testing.T) {
	require.NotEmpty(t, seed.EmbeddedGit())
}
