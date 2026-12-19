package clock

import (
	wallclock "github.com/char2cs/crowbar/extensions/git/internal/bindings/wasi/clocks/wall-clock"
	hostclock "github.com/char2cs/crowbar/extensions/git/internal/host/clock"
)

func Table(source *Clock) hostclock.Imports {
	return hostclock.Imports{
		Now: func() wallclock.DateTime {
			now := source.Now()
			return wallclock.DateTime{Seconds: uint64(now.Unix()), Nanoseconds: uint32(now.Nanosecond())}
		},
		Sleep: source.Sleep,
	}
}
