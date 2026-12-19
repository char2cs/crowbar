package dispatch

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/dispatch/env"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/dispatch/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/dispatch/signal"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/dispatch/state"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/dispatch/system"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/dispatch/workspace"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
	witwallclock "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/wallclock"
)

func Imports() (imports wit.Imports) {
	env.Fill(&imports, scope.From)
	workspace.Fill(&imports, scope.From)
	system.Fill(&imports, scope.From)
	state.Fill(&imports, scope.From)
	signal.Fill(&imports, scope.From)
	return imports
}

func WallClock() (clock witwallclock.Host) {
	var imports wit.Imports
	env.Fill(&imports, nil)
	return imports.WallClock
}
