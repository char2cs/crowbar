package delivery

import "context"

type Follower interface {
	Start(
		ctx context.Context,
	) error
}
