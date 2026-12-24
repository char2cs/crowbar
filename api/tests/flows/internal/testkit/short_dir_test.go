package testkit_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/internal/testkit"

	"github.com/stretchr/testify/require"
)

func TestShortDirLivesAsLongAsTheTest(t *testing.T) {
	var dir string
	t.Run("in use", func(t *testing.T) {
		dir = testkit.ShortDir(t)
		require.DirExists(t, dir)
	})
	require.NoDirExists(t, dir)
}
