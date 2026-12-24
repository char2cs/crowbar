package watch

import "context"

type Proc interface {
	Start(
		ctx context.Context,
	) error
	Stop()
}
