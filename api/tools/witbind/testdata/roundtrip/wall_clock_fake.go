//go:build roundtrip

package roundtrip

import (
	"context"

	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings"
)

type wallClockFake struct {
	now        bindings.WallClockDatetime
	resolution bindings.WallClockDatetime
}

func newWallClockFake() wallClockFake {
	return wallClockFake{
		now:        bindings.WallClockDatetime{Seconds: uint64(1)<<40 | 9, Nanoseconds: 999},
		resolution: bindings.WallClockDatetime{Nanoseconds: 1},
	}
}

func (c wallClockFake) Now(
	_ context.Context,
) (
	bindings.WallClockDatetime,
	error,
) {
	return c.now, nil
}

func (c wallClockFake) Resolution(
	_ context.Context,
) (
	bindings.WallClockDatetime,
	error,
) {
	return c.resolution, nil
}
