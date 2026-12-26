package hook

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/model/hookview"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type handler struct {
	runners Runners
	answers Answers
}

func New(
	runners Runners,
	answers Answers,
) Access {
	return &handler{runners: runners, answers: answers}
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
	return hookview.ReplyView{Body: raw.Body, AskID: raw.Ask}, nil
}

func (a *handler) Holds(
	askID string,
) bool {
	return a.answers.Holds(askID)
}

func (a *handler) Await(
	ctx context.Context,
	askID string,
) (
	answer hookview.AnswerView,
	err error,
) {
	stdout, err := a.answers.Await(ctx, askID)
	if err != nil {
		return hookview.AnswerView{}, err
	}
	return hookview.AnswerView{Stdout: stdout}, nil
}
