package extension

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/schedule"
)

const (
	dispatchFailure = "extension: timer dispatch failed"
	targetSeparator = "/"
)

type scheduleDispatcher struct {
	extension *Extension
}

func (d scheduleDispatcher) Dispatch(
	ctx context.Context,
	tick schedule.Tick,
) {
	call, err := d.extension.scope(ctx, tick.SpaceID)
	if err == nil {
		target := tick.Extension.String() + targetSeparator + tick.Event + targetSeparator + tick.SpaceID
		err = d.extension.Signal(ctx, tick.Extension, tick.Event, target, signalPayload, call)
	}
	if err != nil {
		d.extension.logger.WarnContext(ctx, dispatchFailure, "extension", tick.Extension, "timer", tick.Event, "error", err)
	}
}
