//go:build darwin

package cpu

import (
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/sys/unix"
)

func TestThreadClockID_NamesAReadableClock(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	clockID, err := threadClockID()
	require.NoError(t, err)
	var spec unix.Timespec
	require.NoError(t, unix.ClockGettime(clockID, &spec))
}
