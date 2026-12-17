package command

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

func TestCountExpired(t *testing.T) {
	t.Parallel()

	const settled = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d503"
	tests := []struct {
		name  string
		after time.Duration
		lapse bool
		end   bool
		want  int
	}{
		{name: "live lease", after: time.Minute, want: 0},
		{name: "held past its term", after: domainoperation.DefaultLeaseTerm + time.Minute, want: 1},
		{name: "lapsed", after: time.Minute, lapse: true, want: 1},
		{name: "settled past its term", after: domainoperation.DefaultLeaseTerm + time.Minute, end: true, want: 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx := context.Background()
			ops, _ := newOps(t)
			clock := newClock()
			started := mustStart(t, ops, clock, testSpec(settled))
			if tc.lapse {
				_, err := Lapse(ctx, ops, clock, settled, "timed out")
				require.NoError(t, err)
			}
			if tc.end {
				_, err := Cancel(ctx, ops, clock, settled)
				require.NoError(t, err)
			}

			got, err := CountExpired(ctx, ops, started.CreatedAt.Add(tc.after))

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}
