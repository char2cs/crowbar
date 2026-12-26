package port

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/space"
)

type RenameSpaces interface {
	Get(
		ctx context.Context,
		id string,
	) (
		space.Space,
		error,
	)
}
