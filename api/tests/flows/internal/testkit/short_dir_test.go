package testkit_test

import (
	"net"
	"path/filepath"
	"strings"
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

func TestShortDirHoldsASocketUnderALongTempDir(t *testing.T) {
	t.Setenv("TMPDIR", filepath.Join(t.TempDir(), strings.Repeat("long", 30)))

	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "unix", filepath.Join(testkit.ShortDir(t), "s.sock"))

	require.NoError(t, err)
	require.NoError(t, listener.Close())
}
