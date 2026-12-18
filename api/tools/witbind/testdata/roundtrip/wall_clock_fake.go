//go:build roundtrip

package roundtrip

import (
	"context"

	rtwallclock "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/wallclock"
)

type wallClockFake struct {
	now        rtwallclock.Datetime
	resolution rtwallclock.Datetime
}

func newWallClockFake() wallClockFake {
	return wallClockFake{
		now:        rtwallclock.Datetime{Seconds: uint64(1)<<40 | 9, Nanoseconds: 999},
		resolution: rtwallclock.Datetime{Nanoseconds: 1},
	}
}

func (c wallClockFake) Now(
	_ context.Context,
) (
	rtwallclock.Datetime,
	error,
) {
	return c.now, nil
}

func (c wallClockFake) Resolution(
	_ context.Context,
) (
	rtwallclock.Datetime,
	error,
) {
	return c.resolution, nil
}
