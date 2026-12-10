package contract

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

const exportAction = "action"

func (e *Exports) Action(
	ctx context.Context,
	id string,
	built model.Context,
	values string,
) (
	result runtime.ActionResult,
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
	result runtime.ActionResult,
	err error,
) {
	return e.act(ctx, id, built, values, e.contract.prepareState(built))
}

func (e *Exports) act(
	ctx context.Context,
	id string,
	built model.Context,
	values string,
	state *CallState,
) (
	result runtime.ActionResult,
	err error,
) {
	entered, cancel, wired, err := e.enterWith(ctx, built, state)
	if err != nil {
		return result, err
	}
	defer cancel()
	return settled[runtime.ActionResult](e.instance.Call(entered, exportAction, id, wired, values))
}
