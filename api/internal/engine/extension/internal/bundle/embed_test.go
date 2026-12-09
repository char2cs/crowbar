//go:build gitBundle

package bundle_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
)

func TestEmbeddedGit_HoldsThePinnedPackage(t *testing.T) {
	require.NotEmpty(t, bundle.EmbeddedGit())
}
