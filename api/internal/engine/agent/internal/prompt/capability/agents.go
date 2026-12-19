package capability

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/target"
)

type Agents interface {
	Resolve(
		ctx context.Context,
		threadID string,
		providerID string,
	) (
		target.Target,
		error,
	)
}
