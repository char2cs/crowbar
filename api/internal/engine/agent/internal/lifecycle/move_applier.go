package lifecycle

import "context"

type MoveApplier interface {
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
