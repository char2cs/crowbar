package remover

import "context"

type Stopper interface {
	Stop(
		ctx context.Context,
		threadID string,
	) error
}
