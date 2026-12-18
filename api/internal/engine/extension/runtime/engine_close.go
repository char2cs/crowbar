package runtime

import (
	"context"
	"errors"
)

func (runtime *Engine) Close(ctx context.Context) (err error) {
	return errors.Join(runtime.loader.Close(ctx), runtime.engine.Close(ctx), runtime.native.Close(ctx))
}
