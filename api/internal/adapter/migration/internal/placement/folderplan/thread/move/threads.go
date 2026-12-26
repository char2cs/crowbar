package move

import (
	"context"

	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Threads interface {
	Move(ctx context.Context, thread domainthread.ID, folder string) error
}
