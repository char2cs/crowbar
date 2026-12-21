package reading

import "context"

type Reader interface {
	Tree(
		ctx context.Context,
		space string,
	) (
		snapshot Snapshot,
		err error,
	)
	Icon(
		ctx context.Context,
		space string,
		id string,
	) (
		image []byte,
		err error,
	)
}
