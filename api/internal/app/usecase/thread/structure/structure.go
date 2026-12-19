package structure

import (
	"context"
)

type Structure interface {
	Move(
		ctx context.Context,
		req MoveRequest,
	) error
	CancelMove(
		ctx context.Context,
		id string,
		reason string,
	) error
	Delete(
		ctx context.Context,
		id string,
	) (
		taken []string,
		err error,
	)
}

func New(
	mover Mover,
	canceller MoveCanceller,
	deleter Deleter,
) Structure {
	return &structureService{mover: mover, canceller: canceller, deleter: deleter}
}
