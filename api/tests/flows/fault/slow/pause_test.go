package slow_test

import (
	"context"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/fault/slow"

	"github.com/stretchr/testify/require"
)

func liveContext() (
	context.Context,
	context.CancelFunc,
) {
	return context.WithCancel(context.Background())
}

func cancelledContext() (
	context.Context,
	context.CancelFunc,
) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx, cancel
}

func TestDelayWaitsOrStopsWithContext(t *testing.T) {
	cases := map[string]struct {
		newContext func() (context.Context, context.CancelFunc)
		duration   time.Duration
	}{
		"elapses":   {newContext: liveContext, duration: time.Millisecond},
		"cancelled": {newContext: cancelledContext, duration: time.Hour},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			ctx, cancel := tc.newContext()
			defer cancel()

			slow.Delay(tc.duration)(ctx)
		})
	}
}

func TestArmedPausesOnlyOnceArmed(t *testing.T) {
	paused := 0
	pause, arm := slow.Armed(func(context.Context) { paused++ })

	pause(context.Background())
	require.Zero(t, paused)
	arm()
	pause(context.Background())

	require.Equal(t, 1, paused)
}
