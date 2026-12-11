package file

import "context"

type resolver func(
	ctx context.Context,
	id string,
) (
	place Place,
	err error,
)
