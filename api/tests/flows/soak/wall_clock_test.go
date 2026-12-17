package soak_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/tests/flows/soak"
)

func TestWallClockNowIsTheCurrentTime(t *testing.T) {
	before := time.Now()

	got := soak.WallClock().Now()

	assert.False(t, got.Before(before))
	assert.False(t, got.After(time.Now()))
}

func TestWallClockTickerTicksUntilStopped(t *testing.T) {
	ticks, stop := soak.WallClock().Ticker(time.Millisecond)
	defer stop()

	assert.NotZero(t, <-ticks)
}
