package hook

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/model/hookview"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type handler struct {
	runners Runners
}

func New(
	runners Runners,
) Access {
	return &handler{runners: runners}
}

func (a *handler) Handle(
	ctx context.Context,
	req hookview.Request,
) (
	reply hookview.ReplyView,
	err error,
) {
	if err = a.runners.VerifyHook(req.Token, req.RunnerID); err != nil {
		return hookview.ReplyView{}, fmt.Errorf("hook: verify token: %w", err)
	}
	raw, err := a.runners.Hook(ctx, req.RunnerID, req.Provider, req.Event, req.Body, agent.ChannelHooks)
	if err != nil {
		return hookview.ReplyView{}, err
	}
	return hookview.ReplyView{Body: raw.Body, Held: raw.Held}, nil
}
