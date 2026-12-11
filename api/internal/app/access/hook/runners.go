package hook

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type Runners interface {
	VerifyHook(
		token string,
		runnerID string,
	) error
	Hook(
		ctx context.Context,
		runnerID string,
		provider string,
		event string,
		raw []byte,
		channel agent.Channel,
	) (
		agent.HookReply,
		error,
	)
}
