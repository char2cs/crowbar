package settlement

import "context"

type BootOpRecover interface {
	Run(
		ctx context.Context,
	) error
}
