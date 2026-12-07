//go:build !darwin

package watch

import (
	"fmt"
	"io/fs"
	"syscall"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFileBackend_AnExhaustedInotifyLimitIsTheWatchLimit(t *testing.T) {
	for _, errno := range []syscall.Errno{syscall.EMFILE, syscall.ENFILE, syscall.ENOSPC} {
		err := watchLimit(fmt.Errorf("new fsnotify watcher: %w", errno))

		require.ErrorIs(t, err, ErrWatchLimit, errno.Error())
		require.ErrorIs(t, err, errno, "the cause is kept")
	}
	require.NotErrorIs(t, watchLimit(fs.ErrPermission), ErrWatchLimit)
	require.NoError(t, watchLimit(nil))
}
