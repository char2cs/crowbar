package ambient_test

import (
	"context"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/fake/hermes/ambient"

	"github.com/stretchr/testify/require"
)

func TestClockSleepWaitsOutAShortDelay(t *testing.T) {
	require.NoError(t, ambient.ClockSleep(t.Context(), time.Millisecond))
}

func TestClockSleepStopsWhenTheContextEnds(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	require.ErrorIs(t, ambient.ClockSleep(ctx, time.Hour), context.Canceled)
}
