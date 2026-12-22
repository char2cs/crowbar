package tracking

import "context"

type Reconcile interface {
	Start(
		ctx context.Context,
	) error
}
