package contract

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

const exportServe = "serve"

func (e *Exports) Serve(
	ctx context.Context,
	iface string,
	function string,
	args string,
	built model.Context,
) (
	result string,
	err error,
) {
	entered, cancel, wired, err := e.enter(ctx, built)
	if err != nil {
		return result, err
	}
	defer cancel()
	return settled[string](e.instance.Call(entered, exportServe, iface, function, args, wired))
}
