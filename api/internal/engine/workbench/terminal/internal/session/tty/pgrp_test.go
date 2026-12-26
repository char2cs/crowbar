package tty

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestForegroundPgid(t *testing.T) {
	t.Run("a closed fd reports the ioctl error", func(t *testing.T) {
		_, err := ForegroundPgid(closedFile(t))
		require.Error(t, err)
	})
	t.Run("a live pty reports a positive group", func(t *testing.T) {
		cmd, err := Command("/bin/sleep", []string{"9999"}, t.TempDir(), nil)
		require.NoError(t, err)
		ptmx, err := Start(cmd, 80, 24)
		require.NoError(t, err)
		t.Cleanup(func() {
			require.NoError(t, Kill(cmd.Process))
			Reap(cmd)
			Close(ptmx)
		})
		pgid, err := ForegroundPgid(ptmx)
		require.NoError(t, err)
		assert.Positive(t, pgid)
	})
}
