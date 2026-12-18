package recovery

import "context"

type Operations interface {
	OpenCreates(
		ctx context.Context,
	) (
		[]string,
		error,
	)
}
