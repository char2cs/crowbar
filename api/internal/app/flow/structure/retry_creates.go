package structure

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type RetryCreates interface {
	Retry(
		ctx context.Context,
		thread domain.ThreadID,
	) error
}
