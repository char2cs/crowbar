package lease_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/dismiss"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/lapse"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/lease"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/spy"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

func TestCountExpired(t *testing.T) {
	t.Parallel()

	const settled = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d503"
	tests := []struct {
		name   string
		after  time.Duration
		settle func(context.Context, store.Operations, spy.StepClock) error
		want   int
	}{
		{name: "live lease", settle: leaveAlone, after: time.Minute, want: 0},
		{name: "held past its term", settle: leaveAlone, after: domainoperation.DefaultLeaseTerm + time.Minute, want: 1},
		{name: "lapsed", after: time.Minute, settle: lapseIt, want: 1},
		{name: "settled past its term", after: domainoperation.DefaultLeaseTerm + time.Minute, settle: cancelIt, want: 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx := context.Background()
			ops, _ := spy.NewOps(t)
			clock := spy.NewClock()
			started := spy.MustStart(t, ops, clock, spy.TestSpec(settled))
			require.NoError(t, tc.settle(ctx, ops, clock))

			got, err := lease.CountExpired(ctx, ops, started.CreatedAt.Add(tc.after))

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func lapseIt(
	ctx context.Context,
	ops store.Operations,
	clock spy.StepClock,
) error {
	_, err := lapse.Lapse(ctx, ops, clock, "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d503", "timed out")
	return err
}

func cancelIt(
	ctx context.Context,
	ops store.Operations,
	clock spy.StepClock,
) error {
	_, err := dismiss.Cancel(ctx, ops, clock, "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d503")
	return err
}

func leaveAlone(
	context.Context,
	store.Operations,
	spy.StepClock,
) error {
	return nil
}
