package dispatch

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestWallClockProvidesTheHost(t *testing.T) {
	require.NotNil(t, WallClock())
}
