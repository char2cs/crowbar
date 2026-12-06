package hermesfake_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	hermesfake "github.com/char2cs/crowbar/api/tests/flows/fake/hermes"
)

func TestClockSleepWaitsOutAShortDelay(t *testing.T) {
	require.NoError(t, hermesfake.ClockSleep(t.Context(), time.Millisecond))
}

func TestClockSleepStopsWhenTheContextEnds(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	require.ErrorIs(t, hermesfake.ClockSleep(ctx, time.Hour), context.Canceled)
}
