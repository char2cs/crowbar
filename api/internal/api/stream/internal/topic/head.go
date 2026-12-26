package topic

import (
	"context"
)

type Head interface {
	Head(
		ctx context.Context,
	) (
		cursor Cursor,
		err error,
	)
}
