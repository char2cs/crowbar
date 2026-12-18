package extension_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
)

func TestCrashIsCountedAndTheExtensionKeepsServing(t *testing.T) {
	r := newRig(t)
	r.turnOn(t)

	require.NoError(t, r.ext.Crash(t.Context(), demoID))

	status, err := r.ext.Status(demoID)
	require.NoError(t, err)
	require.Equal(t, uint64(1), status.Crashes)
	require.True(t, r.ext.On(demoID))
	require.NoError(t, r.callTimes(t, 1))
}

func TestRepeatedCrashesNeverLeaveTheExtensionCrashed(t *testing.T) {
	r := newRig(t)
	r.turnOn(t)

	for range ceiling.CrashLimit {
		require.NoError(t, r.ext.Crash(t.Context(), demoID))
	}

	require.True(t, r.ext.On(demoID))
}
