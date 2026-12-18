package surface

import (
	wallclock "github.com/char2cs/crowbar/extensions/git/internal/bindings/wasi/clocks/wall-clock"
	fakeclock "github.com/char2cs/crowbar/extensions/git/internal/fake/clock"
	"github.com/char2cs/crowbar/extensions/git/internal/host/clock"
)

func ClockTable(source *fakeclock.Clock) clock.Imports {
	return clock.Imports{
		Now: func() wallclock.DateTime {
			now := source.Now()
			return wallclock.DateTime{Seconds: uint64(now.Unix()), Nanoseconds: uint32(now.Nanosecond())}
		},
		Sleep: source.Sleep,
	}
}
