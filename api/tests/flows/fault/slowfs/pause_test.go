package slowfs_test

import (
	"context"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/fault/slowfs"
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

			slowfs.Delay(tc.duration)(ctx)
		})
	}
}
