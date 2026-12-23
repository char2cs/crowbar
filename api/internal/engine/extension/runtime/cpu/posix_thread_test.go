//go:build linux

package cpu

import (
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/sys/unix"
)

const missingClock = 1 << 20

func TestPosixThread_RefusesAClockThatDoesNotExist(t *testing.T) {
	_, err := posixThread{clockID: missingClock}.Used()

	require.ErrorIs(t, err, unix.EINVAL)
}
