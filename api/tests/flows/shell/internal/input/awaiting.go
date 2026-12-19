package input

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/wire"
)

const notRenderedSuffix = " is not rendered"

func awaiting(
	ctx context.Context,
	limit wire.Patience,
	retry func(error) bool,
	call func(context.Context) error,
) error {
	ctx, cancel := context.WithTimeout(ctx, limit.Wait)
	defer cancel()
	ticker := time.NewTicker(limit.Poll)
	defer ticker.Stop()
	for {
		err := call(ctx)
		if !retry(err) {
			return err
		}
		select {
		case <-ctx.Done():
			return errors.Join(err, context.Cause(ctx))
		case <-ticker.C:
		}
	}
}

func awaitsTarget(
	err error,
) bool {
	var refused *wire.RefusedError
	return errors.As(err, &refused) && refused.Message == noTypingTargetMsg
}

func awaitsRendering(
	err error,
) bool {
	var refused *wire.RefusedError
	return errors.As(err, &refused) && strings.HasSuffix(refused.Message, notRenderedSuffix)
}
