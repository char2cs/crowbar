package clock_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/clock"
)

func TestClockFunc_After(t *testing.T) {
	var got time.Duration
	stub := clock.Func(func(delay time.Duration) <-chan time.Time {
		got = delay
		return nil
	})

	stub.After(3 * time.Second)

	require.Equal(t, 3*time.Second, got)
}
