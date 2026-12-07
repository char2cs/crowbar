package wacogo

import (
	"context"
	"errors"

	"github.com/partite-ai/wacogo"
)

type LoaderModule struct {
	component *wacogo.Component
}

func (module *LoaderModule) Close(ctx context.Context) (err error) {
	return module.component.Close(ctx)
}

func joinClose(
	ctx context.Context,
	cause error,
	component *wacogo.Component,
) (
	err error,
) {
	return errors.Join(cause, component.Close(ctx))
}
