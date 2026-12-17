package delivery

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/space"
)

type DeliverSpaces interface {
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
