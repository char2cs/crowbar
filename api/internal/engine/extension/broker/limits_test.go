package broker_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
)

func TestDefaultLimits(t *testing.T) {
	limits := broker.DefaultLimits()
	require.Equal(t, ceiling.ProcessesPerExtension, limits.PerOwner)
	require.Equal(t, ceiling.ProcessesTotal, limits.Total)
	require.Equal(t, ceiling.DefaultProcessTimeout, limits.DefaultTimeout)
	require.Equal(t, ceiling.MaxProcessTimeout, limits.MaxTimeout)
	require.Positive(t, limits.Grace)
	require.Positive(t, limits.DrainWait)
}
