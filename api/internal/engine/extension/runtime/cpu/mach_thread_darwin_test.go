package cpu

import (
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMachThread_RefusesAThreadThatDoesNotExist(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	_, err := machThread{}.Used()

	require.ErrorIs(t, err, errThreadInfo)
}
