package thread

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type Retrier interface {
	Retry(
		ctx context.Context,
		thread domain.ThreadID,
	) error
}
