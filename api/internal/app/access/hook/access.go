package hook

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type Access struct {
	runners Runners
	answers Answers
}

func New(
	runners Runners,
	answers Answers,
) *Access {
	return &Access{runners: runners, answers: answers}
}

func (a *Access) Handle(
	ctx context.Context,
	req Request,
) (
	reply model.HookReplyView,
	err error,
) {
	if err = a.runners.VerifyHook(req.Token, req.RunnerID); err != nil {
		return model.HookReplyView{}, fmt.Errorf("hook: verify token: %w", err)
	}
	raw, err := a.runners.Hook(ctx, req.RunnerID, req.Provider, req.Event, req.Body, agent.ChannelHooks)
	if err != nil {
		return model.HookReplyView{}, err
	}
	return model.HookReplyView{Body: raw.Body, AskID: raw.Ask}, nil
}

func (a *Access) Holds(
	askID string,
) bool {
	return a.answers.Holds(askID)
}

func (a *Access) Await(
	ctx context.Context,
	askID string,
) (
	answer model.HookAnswerView,
	err error,
) {
	stdout, err := a.answers.Await(ctx, askID)
	if err != nil {
		return model.HookAnswerView{}, err
	}
	return model.HookAnswerView{Stdout: stdout}, nil
}
