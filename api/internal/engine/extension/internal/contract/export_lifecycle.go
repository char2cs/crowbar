package contract

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
)

const (
	exportActivate   = "activate"
	exportDeactivate = "deactivate"
)

func (e *Exports) Activate(
	ctx context.Context,
	built model.Context,
) (
	err error,
) {
	entered, cancel, wired, err := e.enter(ctx, built)
	if err != nil {
		return err
	}
	defer cancel()
	return settledText(e.instance.Call(entered, exportActivate, wired))
}

func (e *Exports) Deactivate(
	ctx context.Context,
) (
	err error,
) {
	bounded, cancel := context.WithDeadline(ctx, e.clock.Now().Add(ceiling.CallWallClock))
	defer cancel()
	_, err = e.instance.Call(bounded, exportDeactivate)
	return err
}
