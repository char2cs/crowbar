package structure

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/space"
)

type MoveSpaces interface {
	Get(
		ctx context.Context,
		id string,
	) (
		space.Space,
		error,
	)
}
