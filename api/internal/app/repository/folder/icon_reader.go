package folder

import "context"

type IconReader interface {
	Icon(
		ctx context.Context,
		space string,
		id string,
	) (
		image []byte,
		err error,
	)
}
