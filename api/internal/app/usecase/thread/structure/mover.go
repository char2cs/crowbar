package structure

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
)

type Mover interface {
	MoveThread(
		ctx context.Context,
		req structure.MoveThreadRequest,
	) error
}
