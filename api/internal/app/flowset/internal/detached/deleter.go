package detached

import (
	"context"
)

type Deleter interface {
	Folder(
		ctx context.Context,
		space string,
		id string,
	) error
	Thread(
		ctx context.Context,
		id string,
	) (
		deleted []string,
		err error,
	)
}
