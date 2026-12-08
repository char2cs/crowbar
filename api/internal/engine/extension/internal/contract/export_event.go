package contract

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

const exportOnEvent = "on-event"

func (e *Exports) OnEvent(
	ctx context.Context,
	id string,
	name string,
	payload string,
	built model.Context,
) (
	err error,
) {
	entered, cancel, wired, err := e.enter(ctx, built)
	if err != nil {
		return err
	}
	defer cancel()
	_, err = settled[runtime.Unit](e.instance.Call(entered, exportOnEvent, id, name, payload, wired))
	return err
}
