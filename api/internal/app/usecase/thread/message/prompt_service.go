package message

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/app/model/threadargument"
	domainprompt "github.com/char2cs/crowbar/api/internal/domain/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type promptService struct {
	prompter Prompter
}

func (s *promptService) Send(
	ctx context.Context,
	req SendRequest,
) (
	submission model.ThreadPromptSubmissionView,
	err error,
) {
	if err = threadargument.RequireThread(req.Thread); err != nil {
		return model.ThreadPromptSubmissionView{}, fmt.Errorf("thread: send: %w", err)
	}
	retryCtx := domainprompt.WithRetryOf(ctx, req.RetryOf)
	sent, err := s.prompter.Send(retryCtx, req.Thread, req.Text, req.RequestID, req.Provider, engineSelection(req.Selection))
	if err != nil {
		return model.ThreadPromptSubmissionView{}, fmt.Errorf("thread: send %s: %w", req.Thread, err)
	}
	return model.ThreadPromptSubmissionView{RunnerID: sent.RunnerID, TerminalSessionID: sent.TerminalSessionID}, nil
}

func (s *promptService) Retract(
	ctx context.Context,
	id string,
	requestID string,
) (
	result model.ThreadRetractView,
	err error,
) {
	if err = threadargument.RequireThread(id); err != nil {
		return model.ThreadRetractView{}, fmt.Errorf("thread: retract: %w", err)
	}
	retracted, err := s.prompter.Retract(ctx, id, requestID)
	if err != nil {
		return model.ThreadRetractView{}, fmt.Errorf("thread: retract %s: %w", id, err)
	}
	return model.ThreadRetractView{State: retracted.State, Text: retracted.Text}, nil
}

func engineSelection(
	selection *SendSelection,
) *agent.ChatSelection {
	if selection == nil {
		return nil
	}
	return &agent.ChatSelection{Model: selection.Model, Effort: selection.Effort}
}

func New(
	prompter Prompter,
) Prompts {
	return &promptService{prompter: prompter}
}
