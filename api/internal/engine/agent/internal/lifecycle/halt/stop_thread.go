package halt

import (
	"context"
)

type StopThread interface {
	Stop(
		ctx context.Context,
		threadID string,
	) error
}
