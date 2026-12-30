package family_test

import (
	"syscall"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/family"
)

func TestAwait_ReturnsWhenEveryMemberHasEnded(t *testing.T) {
	grown := planted(t, waitsForItsChild)
	found, err := family.Members(grown.leader)
	require.NoError(t, err)
	awaited := make(chan error, 1)
	go func() { awaited <- family.Await(found, nil) }()

	for _, member := range found {
		require.NoError(t, member.Signal(syscall.SIGKILL))
	}

	require.NoError(t, <-awaited)
}

func TestAwait_ReturnsWhenToldToStop(t *testing.T) {
	grown := planted(t, waitsForItsChild)
	found, err := family.Members(grown.leader)
	require.NoError(t, err)
	stop := make(chan struct{})
	close(stop)

	require.NoError(t, family.Await(found, stop))

	assert.NotEmpty(t, members(t, grown.leader))
}
