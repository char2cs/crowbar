package follow

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription/join"
)

type Sink interface {
	join.Pusher
	Await(
		ctx context.Context,
	) (
		ready bool,
	)
}
