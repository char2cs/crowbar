package threadport

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type ThreadsCreations interface {
	CreatedThread(
		ctx context.Context,
		id thread.ID,
	) bool

	RecordThread(
		ctx context.Context,
		id thread.ID,
	)
}
