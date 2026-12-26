package dispatch

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/dispatch/env"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
	witwallclock "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/wallclock"
)

func WallClock() (clock witwallclock.Host) {
	var imports wit.Imports
	env.Fill(&imports, nil)
	return imports.WallClock
}
