package clock_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/clock"
)

func TestClockFunc_After(t *testing.T) {
	var got time.Duration
	clock := clock.Func(func(delay time.Duration) <-chan time.Time {
		got = delay
		return nil
	})

	clock.After(3 * time.Second)

	require.Equal(t, 3*time.Second, got)
}

func TestSystemClock_After(t *testing.T) {
	tests := []struct {
		name  string
		delay time.Duration
	}{
		{"zero delay fires", 0},
		{"short delay fires", time.Millisecond},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fired := clock.System().After(tt.delay)

			require.False(t, (<-fired).IsZero())
		})
	}
}
