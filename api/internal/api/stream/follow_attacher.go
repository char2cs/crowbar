package stream

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/event"
)

type FollowAttacher interface {
	Attach(
		ctx context.Context,
		key string,
		since int64,
		emit func(f event.Frame),
	) error
}
