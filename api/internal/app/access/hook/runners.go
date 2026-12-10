package hook

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type Runners interface {
	Verify(
		ctx context.Context,
		token string,
		server string,
	) (
		agent.Caller,
		error,
	)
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
