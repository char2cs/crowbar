package process_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/process"
)

func TestClockFunc_After(t *testing.T) {
	var got time.Duration
	clock := process.ClockFunc(func(delay time.Duration) <-chan time.Time {
		got = delay
		return nil
	})

	clock.After(3 * time.Second)

	require.Equal(t, 3*time.Second, got)
}
