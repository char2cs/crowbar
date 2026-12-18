package testkit_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/testkit"
)

func TestSocketDir(t *testing.T) {
	var dir string
	t.Run("creates a directory", func(t *testing.T) {
		dir = testkit.SocketDir(t)
		info, err := os.Stat(dir)
		require.NoError(t, err)
		require.True(t, info.IsDir())
	})
	_, err := os.Stat(dir)
	require.ErrorIs(t, err, os.ErrNotExist)
}
