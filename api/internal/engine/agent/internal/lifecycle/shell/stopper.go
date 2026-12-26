package shell

import (
	"context"
)

type Stopper interface {
	Stop(
		ctx context.Context,
		threadID string,
		shellID string,
	) error
}
