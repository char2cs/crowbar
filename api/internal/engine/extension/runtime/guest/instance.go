package guest

import "context"

type Instance interface {
	Call(
		ctx context.Context,
		export string,
		args ...any,
	) (
		results []any,
		err error,
	)
	Usage() (usage Usage)
	Close(ctx context.Context) (err error)
}
