package background

import (
	"context"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/agent/background"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Starter interface {
	Start(
		ctx context.Context,
		start background.Start,
	) (
		thread.ID,
		error,
	)
	Send(
		ctx context.Context,
		owner extension.ID,
		id thread.ID,
		key string,
		text string,
		limit time.Duration,
	) error
	Stop(
		ctx context.Context,
		owner extension.ID,
		key string,
	) error
}
