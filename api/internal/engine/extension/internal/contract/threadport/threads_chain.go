package threadport

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type ThreadsChain interface {
	Depth(
		ctx context.Context,
		thread thread.ID,
	) int

	Carry(
		ctx context.Context,
		thread thread.ID,
		depth int,
	)
}
