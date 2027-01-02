package inquiry_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/inquiry"
)

func TestFlightsLand_WaitsForEveryRiderOfThatRequestAlone(t *testing.T) {
	flights := inquiry.NewFlights()
	ended, cancel := context.WithCancel(t.Context())
	cancel()
	first := flights.Enter("t1", "r1")
	second := flights.Enter("t1", "r1")

	first()
	flying := flights.Land(ended, "t1", "r1")
	other := flights.Land(ended, "t2", "r1")
	second()

	require.ErrorIs(t, flying, context.Canceled)
	require.NoError(t, other)
	assert.NoError(t, flights.Land(ended, "t1", "r1"))
}
