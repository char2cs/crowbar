package migration

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type MoveThreads interface {
	Move(ctx context.Context, thread domain.ThreadID, folder string) error
}
