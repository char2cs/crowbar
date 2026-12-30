package engine

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/internal/stack"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/internal/system"
)

func TestOpenBroker(t *testing.T) {
	out, shut, err := OpenBroker(t.Context(), testEnv(t), stack.Layers{})
	require.NoError(t, err)

	assert.NotNil(t, out.Broker)
	require.NotNil(t, out.State)
	require.NoError(t, shut(t.Context()))
	_, statErr := out.State.Stat(".")
	assert.Error(t, statErr, "the run directory root is closed")
}

type armingClock struct {
	system.Clock
	armed chan time.Duration
}

func (c armingClock) After(
	delay time.Duration,
) <-chan time.Time {
	c.armed <- delay
	return c.Clock.After(delay)
}

func stopAll[S any](
	ctx context.Context,
	drain func(ctx context.Context, scope S),
) {
	var everything S
	drain(ctx, everything)
}

func TestOpenBroker_WaitsOnItsClock(t *testing.T) {
	env := testEnv(t)
	clock := armingClock{Clock: system.NewClock(), armed: make(chan time.Duration, 1)}
	env.Clock = clock
	out, shut, err := OpenBroker(t.Context(), env, stack.Layers{})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, shut(context.Background())) })

	stopAll(t.Context(), out.Broker.Runner.Drain)

	assert.Equal(t, broker.DefaultLimits().DrainWait, <-clock.armed)
}
