package store

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/snapshot"
)

type Threads interface {
	Get(
		ctx context.Context,
		threadID string,
	) (
		snapshot.Thread,
		error,
	)
}
