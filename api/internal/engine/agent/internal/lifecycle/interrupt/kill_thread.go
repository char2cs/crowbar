package interrupt

import (
	"context"
)

type KillThread interface {
	Kill(
		ctx context.Context,
		threadID string,
	) error
}
