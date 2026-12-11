package thread

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type promptService struct {
	prompter Prompter
}

func (s *promptService) Send(
	ctx context.Context,
	req SendRequest,
) (
	submission agent.PromptSubmission,
	err error,
) {
	if err = requireThread(req.Thread); err != nil {
		return agent.PromptSubmission{}, fmt.Errorf("thread: send: %w", err)
	}
	retryCtx := domain.WithPromptRetryOf(ctx, req.RetryOf)
	submission, err = s.prompter.Send(retryCtx, req.Thread, req.Text, req.RequestID, req.Provider, req.Selection)
	if err != nil {
		return agent.PromptSubmission{}, fmt.Errorf("thread: send %s: %w", req.Thread, err)
	}
	return submission, nil
}

func (s *promptService) Retract(
	ctx context.Context,
	id string,
	requestID string,
) (
	result agent.RetractResult,
	err error,
) {
	if err = requireThread(id); err != nil {
		return agent.RetractResult{}, fmt.Errorf("thread: retract: %w", err)
	}
	result, err = s.prompter.Retract(ctx, id, requestID)
	if err != nil {
		return agent.RetractResult{}, fmt.Errorf("thread: retract %s: %w", id, err)
	}
	return result, nil
}
