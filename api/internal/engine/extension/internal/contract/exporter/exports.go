package exporter

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/callstate"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/guest"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

type Exports interface {
	Action(
		ctx context.Context,
		id string,
		built model.Context,
		values string,
	) (
		result wittypes.ActionResult,
		err error,
	)
	Prepare(
		ctx context.Context,
		id string,
		built model.Context,
		values string,
	) (
		result wittypes.ActionResult,
		err error,
	)
	OnEvent(
		ctx context.Context,
		id string,
		name string,
		payload string,
		built model.Context,
	) (
		err error,
	)

	Activate(
		ctx context.Context,
		built model.Context,
	) (
		err error,
	)
	Deactivate(
		ctx context.Context,
	) (
		err error,
	)

	Serve(
		ctx context.Context,
		iface string,
		function string,
		args string,
		built model.Context,
	) (
		result string,
		err error,
	)
	Slot(
		ctx context.Context,
		surface string,
		builts []model.Context,
	) (
		items [][]wittypes.SlotItem,
		err error,
	)
	McpCall(
		ctx context.Context,
		name string,
		args string,
		built model.Context,
	) (
		outcome wittypes.ToolOutcome,
		err error,
	)
}

func New(
	instance guest.Instance,
	clock scope.ContextClock,
	states stateSource,
	leases lapser,
	owner extension.ID,
	name string,
) Exports {
	lapsing := lapsingInstance{Instance: instance, calls: callstate.NewCallStates(), leases: leases, owner: owner.String(), name: name}
	return &invoker{owner: owner.String(), states: states, instance: lapsing, clock: clock}
}
