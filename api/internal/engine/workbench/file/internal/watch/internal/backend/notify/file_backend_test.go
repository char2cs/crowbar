//go:build !darwin

package notify

import (
	"fmt"
	"io/fs"
	"syscall"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/owner"
)

func TestFileBackend_AnExhaustedInotifyLimitIsTheWatchLimit(t *testing.T) {
	for _, errno := range []syscall.Errno{syscall.EMFILE, syscall.ENFILE, syscall.ENOSPC} {
		err := watchLimit(fmt.Errorf("new fsnotify watcher: %w", errno))

		require.ErrorIs(t, err, owner.ErrWatchLimit, errno.Error())
		require.ErrorIs(t, err, errno, "the cause is kept")
	}
	require.NotErrorIs(t, watchLimit(fs.ErrPermission), owner.ErrWatchLimit)
	require.NoError(t, watchLimit(nil))
}
