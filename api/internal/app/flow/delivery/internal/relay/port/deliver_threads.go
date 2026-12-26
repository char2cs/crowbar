package port

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type DeliverThreads interface {
	Get(
		ctx context.Context,
		id thread.ID,
	) (
		threadview.Info,
		error,
	)
}
