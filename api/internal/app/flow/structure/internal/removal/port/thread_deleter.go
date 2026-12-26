package port

import (
	"context"

	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

type ThreadDeleter interface {
	Delete(
		ctx context.Context,
		id domainthread.ID,
	) error
}
