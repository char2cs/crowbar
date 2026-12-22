package provisioning

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Reprovision interface {
	Retry(
		ctx context.Context,
		thread thread.ID,
	) error
}
