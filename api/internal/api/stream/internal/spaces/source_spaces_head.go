package spaces

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/read"
)

type SourceSpacesHead interface {
	Head(
		ctx context.Context,
	) (
		cursor read.ReadCursor,
		err error,
	)
}
