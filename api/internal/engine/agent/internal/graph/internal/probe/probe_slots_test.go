package probe_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/probe"
)

func TestProbeSlots_LimitConcurrentProbesUntilOneIsReleased(t *testing.T) {
	slots := probe.NewProbeSlots()
	releases := make([]func(), 0, probe.ProbeSlotLimit)
	for range probe.ProbeSlotLimit {
		release, err := slots.Acquire(t.Context())
		require.NoError(t, err)
		releases = append(releases, release)
	}
	cancelled, cancel := context.WithCancel(t.Context())
	cancel()

	_, err := slots.Acquire(cancelled)

	require.ErrorIs(t, err, context.Canceled)
	releases[0]()
	releases[0]()
	release, err := slots.Acquire(t.Context())
	require.NoError(t, err)
	assert.NotNil(t, release)
	_, err = slots.Acquire(cancelled)
	require.ErrorIs(t, err, context.Canceled)
}
