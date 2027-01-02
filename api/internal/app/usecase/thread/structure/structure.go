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
		req DeleteRequest,
	) (
		taken []string,
		err error,
	)
}
