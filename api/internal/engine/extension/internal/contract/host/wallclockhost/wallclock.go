package wallclockhost

import (
	"context"
	"math"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

const resolutionNanoseconds = 1

type Import interface {
	Now(
		_ context.Context,
	) (
		result runtime.WallClockDatetime,
		err error,
	)
	Resolution(
		_ context.Context,
	) (
		result runtime.WallClockDatetime,
		err error,
	)
}
type wallClock struct {
	clock scope.Clock
}

func New(
	clock scope.Clock,
) Import {
	return &wallClock{clock: clock}
}

func (w *wallClock) Now(
	_ context.Context,
) (
	result runtime.WallClockDatetime,
	err error,
) {
	now := w.clock.Now()
	return runtime.WallClockDatetime{
		Seconds:     unsigned64(now.Unix()),
		Nanoseconds: unsigned32(now.Nanosecond()),
	}, nil
}

func (w *wallClock) Resolution(
	_ context.Context,
) (
	result runtime.WallClockDatetime,
	err error,
) {
	return runtime.WallClockDatetime{Nanoseconds: resolutionNanoseconds}, nil
}

func unsigned64(
	value int64,
) uint64 {
	if value < 0 {
		return 0
	}
	return uint64(value)
}

func unsigned32(
	value int,
) uint32 {
	if value < 0 || value > math.MaxUint32 {
		return 0
	}
	return uint32(value)
}
