package stream

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type SourceSpaceThreads interface {
	Get(
		ctx context.Context,
		id thread.ID,
	) (
		info threadview.Info,
		err error,
	)
}
