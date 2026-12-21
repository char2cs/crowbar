package displace

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"
)

type SwitchDisplace interface {
	Displace(
		ctx context.Context,
		hold lease.Hold,
		threadID string,
	) (
		retry bool,
		err error,
	)
}
