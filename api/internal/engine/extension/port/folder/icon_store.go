package folder

import "context"

type IconStore interface {
	PutIcon(
		ctx context.Context,
		image []byte,
	) (
		string,
		error,
	)
}
