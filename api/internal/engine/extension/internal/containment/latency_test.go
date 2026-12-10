package containment_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/containment"
)

var errSlow = errors.New("slow failure")

type advancing struct {
	clock *fakeClock
	by    time.Duration
	err   error
}

func (a advancing) call(
	context.Context,
) (
	[]any,
	error,
) {
	a.clock.advance(a.by)
	return nil, a.err
}

func runTimed(
	t *testing.T,
	c *containment.Containment,
	clock *fakeClock,
	by time.Duration,
) {
	t.Helper()
	_, err := c.Run(context.Background(), git, advancing{clock: clock, by: by}.call)
	require.NoError(t, err)
}

func TestLatencyBeforeAnyCall(t *testing.T) {
	c, _ := newFixture()

	p50, p95 := c.Latency(git)

	require.Zero(t, p50)
	require.Zero(t, p95)
}

func TestLatencyIsPerExtension(t *testing.T) {
	c, clock := newFixture()
	runTimed(t, c, clock, 40*time.Millisecond)

	p50, p95 := c.Latency(other)

	require.Zero(t, p50)
	require.Zero(t, p95)
}

func TestLatencyCountsFailedCalls(t *testing.T) {
	c, clock := newFixture()

	_, err := c.Run(context.Background(), git, advancing{clock: clock, by: 25 * time.Millisecond, err: errSlow}.call)
	p50, _ := c.Latency(git)

	require.ErrorIs(t, err, errSlow)
	require.Equal(t, 25*time.Millisecond, p50)
}
