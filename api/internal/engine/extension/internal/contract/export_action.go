package contract

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/callstate"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

const exportAction = "action"

func (e *Exports) Action(
	ctx context.Context,
	id string,
	built model.Context,
	values string,
) (
	result wittypes.ActionResult,
	err error,
) {
	return e.act(ctx, id, built, values, e.contract.callState(built))
}

func (e *Exports) Prepare(
	ctx context.Context,
	id string,
	built model.Context,
	values string,
) (
	result wittypes.ActionResult,
	err error,
) {
	return e.act(ctx, id, built, values, e.contract.prepareState(built))
}

func (e *Exports) act(
	ctx context.Context,
	id string,
	built model.Context,
	values string,
	state *callstate.CallState,
) (
	result wittypes.ActionResult,
	err error,
) {
	entered, cancel, wired, err := e.enterWith(ctx, built, state)
	if err != nil {
		return result, err
	}
	defer cancel()
	return settled[wittypes.ActionResult](e.instance.Call(entered, exportAction, id, wired, values))
}
