package port

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type RetryThreads interface {
	Retry(
		ctx context.Context,
		id thread.ID,
	) error
}
