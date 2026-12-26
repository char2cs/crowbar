package obligation

import (
	"context"
)

type Follower interface {
	Start(
		ctx context.Context,
	) error
}
