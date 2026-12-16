//go:build testhooks

package main

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal"
)

func TestLeaseProbe(
	t *testing.T,
) {
	probe := newHookLeases()

	_, err := probe.expired(t.Context())
	require.ErrorIs(t, err, errLeasesUnbound)

	probe.bind(internal.ExpiredLeases(func(context.Context) (int, error) { return 4, nil }))
	count, err := probe.expired(t.Context())
	require.NoError(t, err)
	assert.Equal(t, 4, count)
}

func TestLeaseOptions_InstallTheProbe(
	t *testing.T,
) {
	assert.Len(t, leaseOptions(newHookLeases()), 1)
}
