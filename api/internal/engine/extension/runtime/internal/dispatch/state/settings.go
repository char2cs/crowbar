package state

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

type ctxSettings struct {
	resolve func(context.Context) wit.Imports
}

func (dispatch ctxSettings) Get(
	ctx context.Context,
	key string,
) (
	result *string,
	err error,
) {
	return dispatch.resolve(ctx).Settings.Get(ctx, key)
}
