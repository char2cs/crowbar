package stream

import "context"

type FollowSink interface {
	ReadPusher
	Await(
		ctx context.Context,
	) (
		ready bool,
	)
}
