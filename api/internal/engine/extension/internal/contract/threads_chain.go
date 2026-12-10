package contract

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type ThreadsChain interface {
	Depth(
		ctx context.Context,
		thread domain.ThreadID,
	) int

	Carry(
		ctx context.Context,
		thread domain.ThreadID,
		depth int,
	)
}
