package folder

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/space"
)

type SpaceRoots interface {
	Get(
		ctx context.Context,
		id string,
	) (
		space.Space,
		error,
	)
}
