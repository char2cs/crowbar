package tty

import (
	"os"
	"testing"

	"github.com/creack/pty"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/sys/unix"
)

func TestPollable(t *testing.T) {
	t.Run("a closed file reports the error", func(t *testing.T) {
		_, err := pollable(closedFile(t))

		require.Error(t, err)
	})

	t.Run("closing the master wakes a blocked read", func(t *testing.T) {
		blocking, tty, err := pty.Open()
		require.NoError(t, err)
		t.Cleanup(func() { _ = tty.Close() })
		ptmx, err := pollable(blocking)
		require.NoError(t, err)
		readErr := make(chan error, 1)
		go func() {
			_, err := ptmx.Read(make([]byte, 1))
			readErr <- err
		}()

		require.NoError(t, ptmx.Close())

		assert.ErrorIs(t, <-readErr, os.ErrClosed)
	})
}

func TestResize(t *testing.T) {
	t.Run("a closed file reports the error", func(t *testing.T) {
		require.Error(t, Resize(closedFile(t), 80, 24))
	})

	t.Run("the pty reports the new size", func(t *testing.T) {
		blocking, tty, err := pty.Open()
		require.NoError(t, err)
		t.Cleanup(func() { _ = tty.Close() })
		ptmx, err := pollable(blocking)
		require.NoError(t, err)
		t.Cleanup(func() { _ = ptmx.Close() })

		require.NoError(t, Resize(ptmx, 101, 33))

		size, err := unix.IoctlGetWinsize(int(tty.Fd()), unix.TIOCGWINSZ)
		require.NoError(t, err)
		assert.Equal(t, [2]uint16{101, 33}, [2]uint16{size.Col, size.Row})
	})
}

func closedFile(
	t *testing.T,
) *os.File {
	t.Helper()
	f, err := os.CreateTemp(t.TempDir(), "closed")
	require.NoError(t, err)
	require.NoError(t, f.Close())
	return f
}
