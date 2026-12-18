package thread

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type ThreadDeleter interface {
	Delete(
		ctx context.Context,
		id domain.ThreadID,
	) error
}
