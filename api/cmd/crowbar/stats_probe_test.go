//go:build testhooks

package main

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/option"
)

func TestStatsProbe(
	t *testing.T,
) {
	probe := newHookStats()
	idle := func(context.Context) error { return nil }
	count := option.ExpiredLeases(func(context.Context) (
		int,
		error,
	) {
		return 4, nil
	})

	_, err := probe.settled(t.Context())
	require.ErrorIs(t, err, errStatsUnbound)

	probe.bindIdle(idle)
	_, err = probe.settled(t.Context())
	require.ErrorIs(t, err, errStatsUnbound)

	probe.bind(count)
	got, err := probe.settled(t.Context())
	require.NoError(t, err)
	assert.Equal(t, 4, got)
}

func TestStatsOptions_InstallTheProbe(
	t *testing.T,
) {
	assert.Len(t, statsOptions(newHookStats()), 2)
}
