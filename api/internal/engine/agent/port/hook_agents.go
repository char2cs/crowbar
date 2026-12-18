package port

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
)

type HookAgents interface {
	HookAgent(
		ctx context.Context,
		runner session.Runner,
	) (
		HookAgent,
		error,
	)
}
