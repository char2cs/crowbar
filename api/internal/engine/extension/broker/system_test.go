package broker_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/quota"
)

func TestSystemBackend(t *testing.T) {
	require.NotNil(t, broker.SystemBackend())
}

func TestSystemClock(t *testing.T) {
	select {
	case <-broker.SystemClock().After(0):
	case <-t.Context().Done():
		require.Fail(t, "timer did not fire")
	}
}

func TestDefaultLimits(t *testing.T) {
	limits := broker.DefaultLimits()
	require.Equal(t, quota.ProcessesPerExtension, limits.PerOwner)
	require.Equal(t, quota.ProcessesTotal, limits.Total)
	require.Equal(t, quota.DefaultProcessTimeout, limits.DefaultTimeout)
	require.Equal(t, quota.MaxProcessTimeout, limits.MaxTimeout)
	require.Positive(t, limits.Grace)
	require.Positive(t, limits.DrainWait)
}
