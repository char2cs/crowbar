package runtime

import (
	"context"
)

func New(
	ctx context.Context,
	config Config,
) (
	engine *Engine,
	err error,
) {
	engine, err = open(ctx, config)
	if err != nil {
		return nil, err
	}
	return engine, nil
}
