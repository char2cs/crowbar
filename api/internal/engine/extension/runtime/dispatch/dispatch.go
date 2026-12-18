package dispatch

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/dispatch/env"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/dispatch/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/dispatch/signal"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/dispatch/state"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/dispatch/system"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/dispatch/workspace"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

func Imports() (imports wit.Imports) {
	env.Fill(&imports, scope.From)
	workspace.Fill(&imports, scope.From)
	system.Fill(&imports, scope.From)
	state.Fill(&imports, scope.From)
	signal.Fill(&imports, scope.From)
	return imports
}

func WallClock() (clock wit.WallClock) {
	var imports wit.Imports
	env.Fill(&imports, nil)
	return imports.WallClock
}
