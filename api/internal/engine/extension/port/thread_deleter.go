package port

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type ThreadDeleter interface {
	Delete(
		ctx context.Context,
		id thread.ID,
	) error
}
