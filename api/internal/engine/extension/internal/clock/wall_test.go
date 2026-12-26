package clock

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestWallClock_Now(t *testing.T) {
	before := time.Now()

	got := NewWall().Now()

	require.False(t, got.Before(before))
	require.False(t, got.After(time.Now()))
}

func TestWallClock_After(t *testing.T) {
	select {
	case fired := <-NewWall().After(time.Millisecond):
		require.False(t, fired.IsZero())
	case <-time.After(time.Minute):
		t.Fatal("the timer never fired")
	}
}
