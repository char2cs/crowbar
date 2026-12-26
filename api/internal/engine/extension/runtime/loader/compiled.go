package loader

import (
	"context"
	"errors"

	"github.com/partite-ai/wacogo"
)

type compiled struct {
	component *wacogo.Component
}

func (module *compiled) Instantiate(
	ctx context.Context,
	options ...wacogo.InstantiateOption,
) (
	component *wacogo.ComponentInstance,
	err error,
) {
	return module.component.Instantiate(ctx, options...)
}

func (module *compiled) Close(ctx context.Context) (err error) {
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
