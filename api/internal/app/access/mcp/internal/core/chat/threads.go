package chat

import (
	"context"
)

type Threads interface {
	List(
		ctx context.Context,
		spaceID string,
	) (
		[]Thread,
		error,
	)
}
