package port

import "context"

type ReconcileDrain interface {
	Drain(
		ctx context.Context,
	) error
}
