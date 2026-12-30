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
	_, err = unix.FcntlInt(uintptr(descriptor), unix.F_GETFD, 0)
	assert.NoError(t, err)

	require.NoError(t, cancel())
}
