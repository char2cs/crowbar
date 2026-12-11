package structure

import "context"

type DueMoves interface {
	Find(
		ctx context.Context,
		thread string,
		requestID string,
	) (
		move DueMove,
		open bool,
		err error,
	)
	Park(
		ctx context.Context,
		thread string,
		requestID string,
		note string,
	) error
	Waiting(
		ctx context.Context,
		space string,
		folder string,
	) (
		[]DueMove,
		error,
	)
}
