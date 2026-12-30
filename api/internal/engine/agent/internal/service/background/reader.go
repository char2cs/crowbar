package background

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/agent/background"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Reader interface {
	Status(
		ctx context.Context,
		id thread.ID,
	) (
		background.ChatStatus,
		error,
	)
	Messages(
		ctx context.Context,
		id thread.ID,
		last int,
	) (
		[]background.Message,
		error,
	)
	Directory(
		ctx context.Context,
		threadID string,
	) (
		string,
		error,
	)
}
