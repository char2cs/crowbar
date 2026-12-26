package engine_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
)

func TestDefaultTimeouts(t *testing.T) {
	timeouts := engine.DefaultTimeouts()
	require.Equal(t, 10*time.Second, timeouts.Stop)
	require.Positive(t, timeouts.Ready)
	require.Positive(t, timeouts.Health)
	require.Positive(t, timeouts.Poll)
}
