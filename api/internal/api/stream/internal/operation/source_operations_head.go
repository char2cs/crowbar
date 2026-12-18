package operation

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/read"
)

type SourceOperationsHead interface {
	Head(
		ctx context.Context,
	) (
		cursor read.ReadCursor,
		err error,
	)
}
