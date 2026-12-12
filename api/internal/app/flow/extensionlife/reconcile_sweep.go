package extensionlife

import "context"

type ReconcileSweep interface {
	Sweep(
		ctx context.Context,
	) error
}
