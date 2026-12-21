package repair

import (
	"context"
)

type Applier interface {
	ApplyMove(
		ctx context.Context,
		id string,
		requestID string,
		note string,
	) error
	FailMove(
		ctx context.Context,
		id string,
		requestID string,
		reason string,
	) error
}
