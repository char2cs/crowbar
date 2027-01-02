package message

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/model/promptview"
	"github.com/char2cs/crowbar/api/internal/app/model/threadargument"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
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
	submission promptview.SubmissionView,
	err error,
) {
	if err = threadargument.RequireThread(req.Thread); err != nil {
		return promptview.SubmissionView{}, fmt.Errorf("thread: send: %w", err)
	}
	retryCtx := domainprompt.WithRetryOf(domainprompt.WithPerson(ctx), req.RetryOf)
	sent, err := s.prompter.Send(retryCtx, req.Thread, req.Text, req.RequestID, req.Provider, engineSelection(req.Selection))
	if err != nil {
		return promptview.SubmissionView{}, fmt.Errorf("thread: send %s: %w", req.Thread, err)
	}
	return promptview.SubmissionView{RunnerID: sent.RunnerID, TerminalSessionID: sent.TerminalSessionID}, nil
}

func (s *promptService) SendQueued(
	ctx context.Context,
	id string,
) error {
	if err := threadargument.RequireThread(id); err != nil {
		return fmt.Errorf("thread: send queued: %w", err)
	}
	if err := s.prompter.ReleaseQueue(ctx, id); err != nil {
		return fmt.Errorf("thread: send queued %s: %w", id, err)
	}
	return nil
}

func (s *promptService) Retract(
	ctx context.Context,
	id string,
	requestID string,
	takeBack string,
) (
	result promptview.RetractView,
	err error,
) {
	if err = threadargument.RequireThread(id); err != nil {
		return promptview.RetractView{}, fmt.Errorf("thread: retract: %w", err)
	}
	retracted, err := s.prompter.Retract(ctx, id, requestID, takeBack)
	if err != nil {
		return promptview.RetractView{}, fmt.Errorf("thread: retract %s: %w", id, err)
	}
	return promptview.RetractView{State: retracted.State, Text: retracted.Text}, nil
}

func (s *promptService) Unqueue(
	ctx context.Context,
	id string,
	requestID string,
	takeBack string,
) (
	result promptview.RetractView,
	err error,
) {
	if err = threadargument.RequireThread(id); err != nil {
		return promptview.RetractView{}, fmt.Errorf("thread: unqueue: %w", err)
	}
	retracted, err := s.prompter.Unqueue(ctx, id, requestID, takeBack)
	if err != nil {
		return promptview.RetractView{}, fmt.Errorf("thread: unqueue %s: %w", id, err)
	}
	return promptview.RetractView{State: retracted.State, Text: retracted.Text}, nil
}

func (s *promptService) Outcomes(
	ctx context.Context,
	id string,
	requestIDs []string,
) (
	outcomes map[string]prompt.Outcome,
	err error,
) {
	if err = threadargument.RequireThread(id); err != nil {
		return nil, fmt.Errorf("thread: prompt outcomes: %w", err)
	}
	if outcomes, err = s.prompter.Outcomes(ctx, id, requestIDs); err != nil {
		return nil, fmt.Errorf("thread: prompt outcomes %s: %w", id, err)
	}
	return outcomes, nil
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
