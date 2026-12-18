package space

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/space"
)

type SpaceReader interface {
	Get(
		ctx context.Context,
		id string,
	) (
		space.Space,
		error,
	)

	List(
		ctx context.Context,
	) (
		[]space.Space,
		error,
	)
}
