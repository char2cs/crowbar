package port

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type HookAgents interface {
	HookAgent(
		ctx context.Context,
		runner model.Runner,
	) (
		HookAgent,
		error,
	)
}
