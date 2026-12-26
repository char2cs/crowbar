package reading

import "context"

type Icons interface {
	Icon(
		ctx context.Context,
		space string,
		id string,
	) (
		image []byte,
		err error,
	)
}
