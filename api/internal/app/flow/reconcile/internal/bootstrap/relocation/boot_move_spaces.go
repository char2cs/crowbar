package relocation

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/space"
)

type BootMoveSpaces interface {
	List(
		ctx context.Context,
	) (
		[]space.Space,
		error,
	)
}
