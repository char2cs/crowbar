//go:build darwin

package wacogo

import (
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/sys/unix"
)

func TestThreadClockID_NamesAReadableClock(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	var spec unix.Timespec
	require.NoError(t, unix.ClockGettime(threadClockID(), &spec))
}
