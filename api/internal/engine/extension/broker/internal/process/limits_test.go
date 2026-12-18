package process_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/process"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
)

func TestDefaultLimits(t *testing.T) {
	limits := process.DefaultLimits()
	require.Equal(t, 4, limits.PerOwner)
	require.Equal(t, 16, limits.Total)
	require.Equal(t, 1<<20, limits.ChildBuffer)
	require.Equal(t, 8<<20, limits.CallOutput)
	require.Equal(t, 10*time.Minute, limits.DefaultTimeout)
	require.Equal(t, 30*time.Minute, limits.MaxTimeout)
	require.Equal(t, 5*time.Second, limits.Grace)
	require.Equal(t, 10*time.Second, limits.DrainWait)
}

func TestRunCapsTheTimeout(t *testing.T) {
	tests := []struct {
		name      string
		requested time.Duration
	}{
		{name: "default", requested: 0},
		{name: "above the cap", requested: time.Hour},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			limits := testLimits()
			limits.DefaultTimeout, limits.MaxTimeout = queueDeadline, queueDeadline
			fx := newFixture(t, limits)
			spec := fx.shell(ownerA, holdScript, newGate(t))
			spec.Timeout = tt.requested
			proc := fx.run(t, spec)
			_, err := proc.Wait(context.Background())
			require.ErrorIs(t, err, ceiling.ErrTimeout)
		})
	}
}
