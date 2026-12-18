package wallclockhost_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/wallclockhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope/scopetest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func TestWallClockImport(t *testing.T) {
	tests := []struct {
		name string
		now  time.Time
		want runtime.WallClockDatetime
	}{
		{name: "the epoch", now: time.Unix(0, 0), want: runtime.WallClockDatetime{}},
		{name: "before the epoch clamps to zero seconds", now: time.Unix(-5, 0), want: runtime.WallClockDatetime{}},
		{name: "seconds and nanoseconds", now: time.Unix(1_800_000_000, 42), want: runtime.WallClockDatetime{Seconds: 1_800_000_000, Nanoseconds: 42}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			clock := wallclockhost.New(scopetest.FixedClock{At: tt.now})

			got, err := clock.Now(context.Background())

			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestWallClockImportResolutionIsOneNanosecond(t *testing.T) {
	clock := wallclockhost.New(scopetest.FixedClock{At: scopetest.Epoch()})

	got, err := clock.Resolution(context.Background())

	require.NoError(t, err)
	require.Equal(t, runtime.WallClockDatetime{Nanoseconds: 1}, got)
}
