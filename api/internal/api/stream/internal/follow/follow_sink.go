package follow

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/join"
)

type FollowSink interface {
	join.ReadPusher
	Await(
		ctx context.Context,
	) (
		ready bool,
	)
}
