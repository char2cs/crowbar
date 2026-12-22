package port

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type MoveRecords interface {
	Get(
		ctx context.Context,
		id string,
	) (
		agent.Thread,
		error,
	)
}
