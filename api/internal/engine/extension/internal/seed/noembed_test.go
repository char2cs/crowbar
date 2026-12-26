//go:build !gitBundle

package seed_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/seed"

	"github.com/stretchr/testify/require"
)

func TestEmbeddedGit_EmptyWithoutGitBundle(t *testing.T) {
	require.Empty(t, seed.EmbeddedGit())
}
