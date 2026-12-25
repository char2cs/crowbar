//go:build testhooks

package probe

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
	probe := New()
	idle := func(context.Context) error { return nil }
	count := option.ExpiredLeases(func(context.Context) (
		int,
		error,
	) {
		return 4, nil
	})

	_, err := probe.Settled(t.Context())
	require.ErrorIs(t, err, errStatsUnbound)

	probe.BindIdle(idle, nil)
	_, err = probe.Settled(t.Context())
	require.ErrorIs(t, err, errStatsUnbound)

	probe.Bind(count)
	got, err := probe.Settled(t.Context())
	require.NoError(t, err)
	assert.Equal(t, 4, got)
}
