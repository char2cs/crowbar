package displace

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"
)

type Displace interface {
	Displace(
		ctx context.Context,
		hold lease.Hold,
		threadID string,
	) (
		retry bool,
		err error,
	)
}
