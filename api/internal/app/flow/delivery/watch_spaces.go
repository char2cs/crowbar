package delivery

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/space"
)

type WatchSpaces interface {
	List(
		ctx context.Context,
	) (
		[]space.Space,
		error,
	)
}
