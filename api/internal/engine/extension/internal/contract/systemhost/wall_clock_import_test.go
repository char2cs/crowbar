package systemhost_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/systemhost"
	witwallclock "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/wallclock"
)

func TestWallClockImport(t *testing.T) {
	tests := []struct {
		name string
		now  time.Time
		want witwallclock.Datetime
	}{
		{name: "the epoch", now: time.Unix(0, 0), want: witwallclock.Datetime{}},
		{name: "before the epoch clamps to zero seconds", now: time.Unix(-5, 0), want: witwallclock.Datetime{}},
		{name: "seconds and nanoseconds", now: time.Unix(1_800_000_000, 42), want: witwallclock.Datetime{Seconds: 1_800_000_000, Nanoseconds: 42}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			clock := systemhost.NewWallClockImport(fixedClock{now: tt.now})

			got, err := clock.Now(context.Background())

			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestWallClockImportResolutionIsOneNanosecond(t *testing.T) {
	clock := systemhost.NewWallClockImport(fixedClock{now: epoch()})

	got, err := clock.Resolution(context.Background())

	require.NoError(t, err)
	require.Equal(t, witwallclock.Datetime{Nanoseconds: 1}, got)
}

type fixedClock struct{ now time.Time }

func (c fixedClock) Now() time.Time { return c.now }

func epoch() time.Time {
	return time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
}
