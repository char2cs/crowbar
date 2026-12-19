package migration

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type MoveThreads interface {
	Move(ctx context.Context, thread thread.ID, folder string) error
}
