package hookview

import "context"

type Waiter interface {
	Await(
		ctx context.Context,
	) (
		stdout []byte,
		err error,
	)
}
