package double_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/double"
)

func TestTickingClockTicksItsInstantUntilStopped(t *testing.T) {
	at := time.Unix(5, 0)
	clock := double.TickingClock{At: at}
	require.Equal(t, at, clock.Now())
	ticks, stop := clock.Ticker(time.Second)
	require.Equal(t, at, <-ticks)
	require.Equal(t, at, <-ticks)
	stop()
}
