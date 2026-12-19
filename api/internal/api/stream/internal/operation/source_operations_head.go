package operation

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/read"
)

type Head interface {
	Head(
		ctx context.Context,
	) (
		cursor read.Cursor,
		err error,
	)
}
