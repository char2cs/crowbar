//go:build !gitBundle

package bundle_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
)

func TestEmbeddedGit_EmptyWithoutGitBundle(t *testing.T) {
	require.Empty(t, bundle.EmbeddedGit())
}
