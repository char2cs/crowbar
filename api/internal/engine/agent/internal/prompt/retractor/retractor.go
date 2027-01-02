package retractor

import (
	"context"
)

type Retractor interface {
	Retract(
		ctx context.Context,
		threadID string,
		requestID string,
	) (
		Result,
		error,
	)
	Unqueue(
		ctx context.Context,
		threadID string,
		requestID string,
	) (
		Result,
		error,
	)
}
