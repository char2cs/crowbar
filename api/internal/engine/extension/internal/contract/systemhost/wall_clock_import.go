package systemhost

import (
	"context"
	"math"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	witwallclock "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/wallclock"
)

const resolutionNanoseconds = 1

type WallClockImport struct {
	clock scope.ContextClock
}

func NewWallClockImport(
	clock scope.ContextClock,
) *WallClockImport {
	return &WallClockImport{clock: clock}
}

func (w *WallClockImport) Now(
	_ context.Context,
) (
	result witwallclock.Datetime,
	err error,
) {
	now := w.clock.Now()
	return witwallclock.Datetime{
		Seconds:     unsigned64(now.Unix()),
		Nanoseconds: unsigned32(now.Nanosecond()),
	}, nil
}

func (w *WallClockImport) Resolution(
	_ context.Context,
) (
	result witwallclock.Datetime,
	err error,
) {
	return witwallclock.Datetime{Nanoseconds: resolutionNanoseconds}, nil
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
