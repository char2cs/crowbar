package thread

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
)

type Structure interface {
	Move(
		ctx context.Context,
		req structure.MoveThreadRequest,
	) error
	CancelMove(
		ctx context.Context,
		id string,
		reason string,
	) error
	Delete(
		ctx context.Context,
		id string,
	) error
}
