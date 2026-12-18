package clock_test

import (
	"testing"
	"time"

	wallclock "github.com/char2cs/crowbar/extensions/git/internal/bindings/wasi/clocks/wall-clock"
	fakeclock "github.com/char2cs/crowbar/extensions/git/internal/fake/clock"
	"github.com/char2cs/crowbar/extensions/git/internal/host/clock"
)

func tableOver(source *fakeclock.Clock) clock.Imports {
	return clock.Imports{
		Now: func() wallclock.DateTime {
			now := source.Now()
			return wallclock.DateTime{Seconds: uint64(now.Unix()), Nanoseconds: uint32(now.Nanosecond())}
		},
		Sleep: source.Sleep,
	}
}

type nowCase struct {
	name  string
	start time.Time
}

func (tc nowCase) run(t *testing.T) {
	got := clock.New(tableOver(fakeclock.NewClock(tc.start))).Now()
	if !got.Equal(tc.start) {
		t.Fatalf("got %v, want %v", got, tc.start)
	}
}

func TestNowReadsTheWallClock(t *testing.T) {
	cases := []nowCase{
		{"whole second", time.Date(2026, time.March, 4, 5, 6, 7, 0, time.UTC)},
		{"with nanoseconds", time.Date(2026, time.March, 4, 5, 6, 7, 123456789, time.UTC)},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
