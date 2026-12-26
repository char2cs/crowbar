package obligation

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Moves interface {
	Find(
		ctx context.Context,
		thread string,
		requestID string,
	) (
		move extension.DueMove,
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
		[]extension.DueMove,
		error,
	)
}
