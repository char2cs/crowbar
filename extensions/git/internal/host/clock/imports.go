package clock

import (
	"time"

	wallclock "github.com/char2cs/crowbar/extensions/git/internal/bindings/wasi/clocks/wall-clock"
)

type Imports struct {
	Now   func() wallclock.DateTime
	Sleep func(pause time.Duration)
}
