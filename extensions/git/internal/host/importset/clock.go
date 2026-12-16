//go:build tinygo

package importset

import (
	"time"

	wallclock "github.com/char2cs/crowbar/extensions/git/internal/bindings/wasi/clocks/wall-clock"
	"github.com/char2cs/crowbar/extensions/git/internal/host/clock"
)

func clockImports() clock.Imports {
	return clock.Imports{
		Now:   wallclock.Now,
		Sleep: time.Sleep,
	}
}
