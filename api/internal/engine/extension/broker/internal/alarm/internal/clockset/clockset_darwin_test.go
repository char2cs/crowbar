//go:build cgo

package clockset_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/sys/unix"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/alarm/internal/clockset"
)

func TestWatch_GivesADescriptorUntilCancelled(t *testing.T) {
	descriptor, cancel, err := clockset.Watch()
	require.NoError(t, err)
	flags, err := unix.FcntlInt(uintptr(descriptor), unix.F_GETFD, 0)
	require.NoError(t, err)
	assert.NotZero(t, flags&unix.FD_CLOEXEC, "a program the daemon starts would inherit it")

	require.NoError(t, cancel())
}
