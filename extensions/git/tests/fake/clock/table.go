package clock

import (
	"math"

	hostclock "github.com/char2cs/crowbar/extensions/git/internal/host/clock"
	wallclock "github.com/char2cs/crowbar/extensions/guest/bindings/wasi/clocks/wall-clock"
)

func Table(source *Clock) hostclock.Imports {
	return hostclock.Imports{
		Now: func() wallclock.DateTime {
			now := source.Now()
			return wallclock.DateTime{Seconds: uint64(max(now.Unix(), 0)), Nanoseconds: uint32(min(max(now.Nanosecond(), 0), math.MaxInt32))}
		},
		Sleep: source.Sleep,
	}
}
