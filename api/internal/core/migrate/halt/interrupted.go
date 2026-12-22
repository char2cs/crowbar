package halt

import (
	"context"
	"errors"
)

func Interrupted(
	ctx context.Context,
	err error,
) bool {
	return err != nil && ctx.Err() != nil && errors.Is(err, ctx.Err())
}
