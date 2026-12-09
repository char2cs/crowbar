package shell

import (
	"context"
	"errors"
	"strings"
	"time"
)

const notRenderedSuffix = " is not rendered"

func awaiting(
	ctx context.Context,
	limit patience,
	retry func(error) bool,
	call func(context.Context) error,
) error {
	ctx, cancel := context.WithTimeout(ctx, limit.wait)
	defer cancel()
	ticker := time.NewTicker(limit.poll)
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
	var refused *RefusedError
	return errors.As(err, &refused) && refused.Message == noTypingTargetMsg
}

func awaitsRendering(
	err error,
) bool {
	var refused *RefusedError
	return errors.As(err, &refused) && strings.HasSuffix(refused.Message, notRenderedSuffix)
}
