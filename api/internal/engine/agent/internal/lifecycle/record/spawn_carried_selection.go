package record

import (
	"context"
)

type SpawnCarriedSelection interface {
	Commit(
		ctx context.Context,
		threadID string,
		model string,
		effort string,
	) error
}
