package thread

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Retrier interface {
	Retry(
		ctx context.Context,
		thread thread.ID,
	) error
}
