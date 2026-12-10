package hook

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type Access struct {
	runners Runners
}

func New(
	runners Runners,
) *Access {
	return &Access{runners: runners}
}

func (a *Access) Handle(
	ctx context.Context,
	req Request,
) (
	reply agent.HookReply,
	err error,
) {
	if _, err = a.runners.Verify(ctx, req.Token, req.Server); err != nil {
		return agent.HookReply{}, fmt.Errorf("hook: verify token: %w", err)
	}
	return a.runners.Hook(ctx, req.RunnerID, req.Provider, req.Event, req.Body, agent.ChannelHooks)
}
