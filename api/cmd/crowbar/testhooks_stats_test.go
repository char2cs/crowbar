//go:build testhooks

package main

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal"
)

func TestStatsProbe(
	t *testing.T,
) {
	probe := newHookStats()

	_, err := probe.expired(t.Context())
	require.ErrorIs(t, err, errStatsUnbound)

	probe.bind(internal.ExpiredLeases(func(context.Context) (int, error) { return 4, nil }))
	count, err := probe.expired(t.Context())
	require.NoError(t, err)
	assert.Equal(t, 4, count)
}

func TestStatsProbe_Idle(
	t *testing.T,
) {
	probe := newHookStats()

	require.ErrorIs(t, probe.idle(t.Context()), errStatsUnbound)

	probe.bindIdle(func(context.Context) error { return nil })
	require.NoError(t, probe.idle(t.Context()))
}

func TestStatsOptions_InstallTheProbe(
	t *testing.T,
) {
	assert.Len(t, statsOptions(newHookStats()), 2)
}
