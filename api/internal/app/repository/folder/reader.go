package folder

import (
	"context"
)

type Reader interface {
	Tree(
		ctx context.Context,
		space string,
	) (
		Snapshot,
		error,
	)
}
