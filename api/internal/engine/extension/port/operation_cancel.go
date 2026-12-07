package port

import "context"

type OperationCancel interface {
	Cancelled(
		ctx context.Context,
		id string,
	) (
		bool,
		error,
	)
}
