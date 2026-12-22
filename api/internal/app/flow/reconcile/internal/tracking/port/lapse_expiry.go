package port

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type LapseExpiry interface {
	Expire(
		ctx context.Context,
		fact event.Fact,
	) error
	Get(
		ctx context.Context,
		id string,
	) (
		agent.Thread,
		error,
	)
}
