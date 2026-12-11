package thread

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type Creation interface {
	Create(
		ctx context.Context,
		req newthread.CreateRequest,
	) (
		thread agent.Thread,
		err error,
	)
}
