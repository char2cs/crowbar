package watcher

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/space"
)

type Spaces interface {
	List(
		ctx context.Context,
	) (
		[]space.Space,
		error,
	)
}
