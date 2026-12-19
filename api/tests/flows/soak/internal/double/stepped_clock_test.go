package double_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/double"
)

func TestSteppedClockAdvancesAMinutePerReading(t *testing.T) {
	clock := &double.SteppedClock{At: time.Unix(0, 0)}
	require.Equal(t, time.Unix(60, 0), clock.Now())
	require.Equal(t, time.Unix(120, 0), clock.Now())
	ticks, stop := clock.Ticker(time.Second)
	require.Nil(t, ticks)
	stop()
}
