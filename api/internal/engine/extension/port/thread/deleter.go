package thread

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Deleter interface {
	Delete(
		ctx context.Context,
		id thread.ID,
	) error
}
