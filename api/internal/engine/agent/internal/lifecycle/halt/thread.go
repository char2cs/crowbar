package halt

import (
	"context"
)

type Thread interface {
	Stop(
		ctx context.Context,
		threadID string,
	) error
}
