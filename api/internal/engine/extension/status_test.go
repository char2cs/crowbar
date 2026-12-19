package extension_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/origin"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension"
)

func TestStatus(t *testing.T) {
	tests := []struct {
		name  string
		calls int
		want  extension.Status
	}{
		{"an extension that never ran", 0, extension.Status{CacheEntries: 3}},
		{"an extension that served calls", 2, extension.Status{Instances: 1, Memory: 4096, Calls: 2, CacheEntries: 3}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			r.turnOn(t)
			require.NoError(t, r.callTimes(t, tt.calls))

			status, err := r.ext.Status(demoID)

			require.NoError(t, err)
			status.P50, status.P95 = 0, 0
			require.Equal(t, tt.want, status)
		})
	}
}

func TestStatus_LatencyIsReportedAfterCalls(t *testing.T) {
	r := newRig(t)
	r.turnOn(t)
	_, err := r.ext.Action(context.Background(), demoID, "demo.act", origin.User(), inSpaceOne(), "{}")
	require.NoError(t, err)

	status, err := r.ext.Status(demoID)

	require.NoError(t, err)
	require.GreaterOrEqual(t, status.P95, status.P50)
	require.Positive(t, status.P95)
}
