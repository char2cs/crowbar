package folder

import "context"

type Reader interface {
	Tree(
		ctx context.Context,
		space string,
	) (
		snapshot Snapshot,
		err error,
	)
}
