package exporter

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/guest"
)

type Exports struct {
	Actions   Actions
	Lifecycle Lifecycle
	Calls     Calls
}

func New(
	instance guest.Instance,
	clock scope.ContextClock,
	states stateSource,
) Exports {
	invoking := &invoker{states: states, instance: instance, clock: clock}
	return Exports{Actions: invoking, Lifecycle: invoking, Calls: invoking}
}
