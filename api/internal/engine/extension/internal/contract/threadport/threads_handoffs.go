package threadport

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type ThreadsHandoffs interface {
	Names(
		ctx context.Context,
		owner extension.ID,
		thread thread.ID,
	) bool
}
