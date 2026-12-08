package thread

import "context"

type RecoverOperations interface {
	OpenCreates(
		ctx context.Context,
	) (
		[]string,
		error,
	)
}
