package structure

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/space"
)

type DueSpaces interface {
	Get(
		ctx context.Context,
		id string,
	) (
		space.Space,
		error,
	)
}
