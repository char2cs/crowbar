package harness_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/harness"
)

func TestWallClockNowIsTheCurrentTime(t *testing.T) {
	before := time.Now()

	got := harness.WallClock().Now()

	assert.False(t, got.Before(before))
	assert.False(t, got.After(time.Now()))
}

func TestWallClockTickerTicksUntilStopped(t *testing.T) {
	ticks, stop := harness.WallClock().Ticker(time.Millisecond)
	defer stop()

	assert.NotZero(t, <-ticks)
}
