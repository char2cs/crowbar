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
	entered, cancel, wired, err := e.enter(ctx, built)
	if err != nil {
		return result, err
	}
	defer cancel()
	return settled[runtime.ActionResult](e.instance.Call(entered, exportAction, id, wired, values))
}
