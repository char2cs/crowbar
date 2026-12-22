package reprovisioning

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Reprovisioner interface {
	Retry(
		ctx context.Context,
		thread thread.ID,
	) error
}
