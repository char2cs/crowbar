package keyed

import "context"

type Writer interface {
	Create(
		ctx context.Context,
		importName string,
		args []byte,
		run Run,
	) (
		result []byte,
		err error,
	)
}
