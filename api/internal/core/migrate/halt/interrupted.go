package halt

import "context"

func Interrupted(
	ctx context.Context,
	err error,
) bool {
	return err != nil && ctx.Err() != nil
}
