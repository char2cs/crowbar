package reconcile

import "context"

type BootOpRecover interface {
	Run(
		ctx context.Context,
	) error
}
